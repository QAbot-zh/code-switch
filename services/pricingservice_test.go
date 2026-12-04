package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

	modelpricing "codeswitch/resources/model-pricing"
)

func newTestPricingService(t *testing.T, ps *ProviderService) *PricingService {
	t.Helper()
	dir := t.TempDir()
	svc, err := modelpricing.NewService()
	if err != nil {
		t.Fatalf("modelpricing.NewService() error: %v", err)
	}
	return &PricingService{
		pricing:         svc,
		providerService: ps,
		overridePath:    filepath.Join(dir, pricingOverrideFile),
		metaPath:        filepath.Join(dir, pricingMetaFile),
		customPath:      filepath.Join(dir, pricingCustomFile),
		upstreamURL:     pricingUpstreamURL,
		openRouterURL:   openRouterModelsURL,
		httpClient:      &http.Client{},
	}
}

func TestPricingServiceCustomOverridesAndUpstreamUpdate(t *testing.T) {
	// 构造含 >= 50 条记录的模拟 LiteLLM 价格表
	payload := make(map[string]map[string]float64, 55)
	for i := 0; i < 55; i++ {
		payload[fmt.Sprintf("litellm-model-%02d", i)] = map[string]float64{
			"input_cost_per_token":  0.000001,
			"output_cost_per_token": 0.000002,
		}
	}
	payloadBytes, _ := json.Marshal(payload)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(payloadBytes)
	}))
	defer server.Close()

	ps := newTestPricingService(t, nil)
	ps.upstreamURL = server.URL
	ps.httpClient = server.Client()

	// 1. 添加自定义模型价格
	status, err := ps.UpsertCustomPricing("my-private-model", modelpricing.PricingEntry{
		InputCostPerToken:  0.000004,
		OutputCostPerToken: 0.000012,
	})
	if err != nil {
		t.Fatalf("UpsertCustomPricing error: %v", err)
	}
	if status.CustomCount != 1 {
		t.Fatalf("expected CustomCount=1, got %d", status.CustomCount)
	}

	// 2. 校验拒绝负数价格
	if _, err := ps.UpsertCustomPricing("bad-model", modelpricing.PricingEntry{InputCostPerToken: -1}); err == nil {
		t.Fatalf("expected error for negative pricing")
	}

	// 3. 从上游（LiteLLM）拉取更新后，自定义覆写应仍然保留
	status, err = ps.UpdateFromUpstream()
	if err != nil {
		t.Fatalf("UpdateFromUpstream error: %v", err)
	}
	if status.Source != "upstream" || status.ModelCount != 55 || status.CustomCount != 1 {
		t.Fatalf("unexpected status after upstream update: %+v", status)
	}
	if _, _, ok := ps.pricing.LookupStrict("my-private-model"); !ok {
		t.Fatalf("expected custom model to remain after UpdateFromUpstream")
	}

	// 4. 验证重新 Start() 能从磁盘恢复基础表与自定义覆写
	reloadedSvc, err := modelpricing.NewService()
	if err != nil {
		t.Fatalf("NewService() error: %v", err)
	}
	ps2 := &PricingService{
		pricing:      reloadedSvc,
		overridePath: ps.overridePath,
		metaPath:     ps.metaPath,
		customPath:   ps.customPath,
		httpClient:   server.Client(),
	}
	if err := ps2.Start(); err != nil {
		t.Fatalf("Start() error: %v", err)
	}
	customItems, err := ps2.ListCustomPricings()
	if err != nil {
		t.Fatalf("ListCustomPricings error: %v", err)
	}
	if len(customItems) != 1 || customItems[0].Model != "my-private-model" {
		t.Fatalf("unexpected custom items after restart: %+v", customItems)
	}

	// 5. 测试从已有模型复制价格
	status, err = ps2.CopyPricingFromModel("litellm-model-00", "copied-target-model")
	if err != nil {
		t.Fatalf("CopyPricingFromModel error: %v", err)
	}
	if status.CustomCount != 2 {
		t.Fatalf("expected CustomCount=2 after copy, got %d", status.CustomCount)
	}
	copiedEntry, ok := ps2.pricing.GetPricingEntry("copied-target-model")
	if !ok || copiedEntry.InputCostPerToken != 0.000001 || copiedEntry.OutputCostPerToken != 0.000002 {
		t.Fatalf("unexpected copied entry: %+v (ok=%v)", copiedEntry, ok)
	}

	// 6. 测试搜索已有模型
	options, err := ps2.ListAvailablePricingModels("copied-target", 10)
	if err != nil {
		t.Fatalf("ListAvailablePricingModels error: %v", err)
	}
	if len(options) != 1 || !options[0].IsCustom || options[0].Model != "copied-target-model" {
		t.Fatalf("unexpected available options: %+v", options)
	}

	// 7. 测试删除自定义覆写
	status, err = ps2.DeleteCustomPricing("my-private-model")
	if err != nil {
		t.Fatalf("DeleteCustomPricing error: %v", err)
	}
	if status.CustomCount != 1 {
		t.Fatalf("expected CustomCount=1 after delete, got %d", status.CustomCount)
	}
}

func TestListUnpricedProviderModels(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	t.Setenv("USERPROFILE", tmpHome)

	providerSvc := NewProviderService()
	if err := providerSvc.SaveProviders("claude", []Provider{
		{
			ID:      1,
			Name:    "ClaudeActive",
			APIURL:  "https://example.com",
			APIKey:  "sk-test",
			Enabled: true,
			SupportedModels: map[string]bool{
				"gpt-4o":                  true, // 内置表已有
				"brand-new-unpriced-x1":   true, // 缺失价格
				"claude-*":                true, // 通配符应忽略
				"disabled-flag-in-map":    false,
			},
		},
		{
			ID:      2,
			Name:    "ClaudeDisabled",
			APIURL:  "https://example.com",
			APIKey:  "sk-test",
			Enabled: false,
			SupportedModels: map[string]bool{
				"disabled-provider-model": true, // 禁用渠道应忽略
			},
		},
	}); err != nil {
		t.Fatalf("SaveProviders(claude) error: %v", err)
	}

	if err := providerSvc.SaveProviders("codex", []Provider{
		{
			ID:      1,
			Name:    "CodexActive",
			APIURL:  "https://example.com",
			APIKey:  "sk-test",
			Enabled: true,
			SupportedModels: map[string]bool{
				"brand-new-unpriced-x1": true, // 与 claude 重复，应合并平台与渠道
				"codex-unpriced-y2":     true,
			},
		},
	}); err != nil {
		t.Fatalf("SaveProviders(codex) error: %v", err)
	}

	ps := newTestPricingService(t, providerSvc)
	unpriced, err := ps.ListUnpricedProviderModels()
	if err != nil {
		t.Fatalf("ListUnpricedProviderModels error: %v", err)
	}
	if len(unpriced) != 2 {
		t.Fatalf("expected 2 unpriced models, got %d: %+v", len(unpriced), unpriced)
	}
	if unpriced[0].Model != "brand-new-unpriced-x1" || len(unpriced[0].Platforms) != 2 || len(unpriced[0].Providers) != 2 {
		t.Fatalf("unexpected first unpriced model: %+v", unpriced[0])
	}
	if unpriced[1].Model != "codex-unpriced-y2" {
		t.Fatalf("unexpected second unpriced model: %+v", unpriced[1])
	}

	// 为 brand-new-unpriced-x1 配置自定义价格后，应从清单消失
	if _, err := ps.UpsertCustomPricing("brand-new-unpriced-x1", modelpricing.PricingEntry{
		InputCostPerToken:  0.000003,
		OutputCostPerToken: 0.000015,
	}); err != nil {
		t.Fatalf("UpsertCustomPricing error: %v", err)
	}
	unpricedAfter, err := ps.ListUnpricedProviderModels()
	if err != nil {
		t.Fatalf("ListUnpricedProviderModels after upsert error: %v", err)
	}
	if len(unpricedAfter) != 1 || unpricedAfter[0].Model != "codex-unpriced-y2" {
		t.Fatalf("expected only codex-unpriced-y2 left, got %+v", unpricedAfter)
	}
}

func TestFetchOpenRouterModels(t *testing.T) {
	var hits int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"data": [
				{
					"id": "anthropic/claude-sonnet-4",
					"name": "Anthropic: Claude Sonnet 4",
					"pricing": {
						"prompt": "0.000003",
						"completion": "0.000015",
						"input_cache_read": "0.0000003",
						"input_cache_write": "0.00000375"
					}
				},
				{
					"id": "openrouter/auto",
					"name": "Auto Router",
					"pricing": {
						"prompt": "-1",
						"completion": "-1"
					}
				}
			]
		}`))
	}))
	defer server.Close()

	ps := newTestPricingService(t, nil)
	ps.openRouterURL = server.URL
	ps.httpClient = server.Client()

	models, err := ps.FetchOpenRouterModels(false)
	if err != nil {
		t.Fatalf("FetchOpenRouterModels error: %v", err)
	}
	if len(models) != 2 {
		t.Fatalf("expected 2 models, got %d", len(models))
	}
	if models[0].ID != "anthropic/claude-sonnet-4" ||
		models[0].InputCostPerToken != 0.000003 ||
		models[0].OutputCostPerToken != 0.000015 ||
		models[0].CacheReadInputTokenCost != 0.0000003 ||
		models[0].CacheCreationInputTokenCost != 0.00000375 {
		t.Fatalf("unexpected parsed model[0]: %+v", models[0])
	}
	if models[1].ID != "openrouter/auto" || models[1].InputCostPerToken != 0 || models[1].OutputCostPerToken != 0 {
		t.Fatalf("expected negative openrouter pricing clamped to 0, got %+v", models[1])
	}

	// 二次调用应命中缓存
	if _, err := ps.FetchOpenRouterModels(false); err != nil {
		t.Fatalf("cached FetchOpenRouterModels error: %v", err)
	}
	if atomic.LoadInt32(&hits) != 1 {
		t.Fatalf("expected 1 HTTP call due to cache, got %d", hits)
	}

	// forceRefresh 应触发新请求
	if _, err := ps.FetchOpenRouterModels(true); err != nil {
		t.Fatalf("forceRefresh FetchOpenRouterModels error: %v", err)
	}
	if atomic.LoadInt32(&hits) != 2 {
		t.Fatalf("expected 2 HTTP calls after forceRefresh, got %d", hits)
	}
}
