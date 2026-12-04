package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	modelpricing "codeswitch/resources/model-pricing"
)

const (
	pricingOverrideFile = "model_prices.json"
	pricingMetaFile     = "model_prices.meta.json"
	pricingCustomFile   = "model_prices_custom.json"
	pricingUpstreamURL  = "https://raw.githubusercontent.com/BerriAI/litellm/litellm_internal_staging/model_prices_and_context_window.json"
	openRouterModelsURL = "https://openrouter.ai/api/v1/models"
	pricingMinEntries   = 50
	pricingHTTPTimeout  = 30 * time.Second
	openRouterCacheTTL  = 5 * time.Minute
)

// PricingStatus 描述当前定价数据来源，用于前端展示。
type PricingStatus struct {
	Source       string `json:"source"`
	UpdatedAt    string `json:"updated_at"`
	ModelCount   int    `json:"model_count"`
	CustomCount  int    `json:"custom_count"`
	FetchedURL   string `json:"fetched_url,omitempty"`
	ImportedPath string `json:"imported_path,omitempty"`
	UpstreamURL  string `json:"upstream_url"`
	OverridePath string `json:"override_path"`
}

// UnpricedModelInfo 描述当前可用渠道白名单中未配置价格的模型。
type UnpricedModelInfo struct {
	Model     string   `json:"model"`
	Platforms []string `json:"platforms"`
	Providers []string `json:"providers"`
}

// CustomPricingItem 描述用户自定义覆写的单个模型价格。
type CustomPricingItem struct {
	Model                       string  `json:"model"`
	InputCostPerToken           float64 `json:"input_cost_per_token"`
	OutputCostPerToken          float64 `json:"output_cost_per_token"`
	CacheCreationInputTokenCost float64 `json:"cache_creation_input_token_cost"`
	CacheReadInputTokenCost     float64 `json:"cache_read_input_token_cost"`
}

// ModelPricingOption 描述价格表中可用于参考同步的已有模型。
type ModelPricingOption struct {
	Model                       string  `json:"model"`
	IsCustom                    bool    `json:"is_custom"`
	InputCostPerToken           float64 `json:"input_cost_per_token"`
	OutputCostPerToken          float64 `json:"output_cost_per_token"`
	CacheCreationInputTokenCost float64 `json:"cache_creation_input_token_cost"`
	CacheReadInputTokenCost     float64 `json:"cache_read_input_token_cost"`
}

// OpenRouterModelPricing 描述从 OpenRouter 抓取的参考模型价格。
type OpenRouterModelPricing struct {
	ID                          string  `json:"id"`
	Name                        string  `json:"name"`
	InputCostPerToken           float64 `json:"input_cost_per_token"`
	OutputCostPerToken          float64 `json:"output_cost_per_token"`
	CacheCreationInputTokenCost float64 `json:"cache_creation_input_token_cost"`
	CacheReadInputTokenCost     float64 `json:"cache_read_input_token_cost"`
}

// PricingService 管理用户级覆盖文件、自定义单模型价格与拉取/导入逻辑。
type PricingService struct {
	mu                 sync.Mutex
	pricing            *modelpricing.Service
	providerService    *ProviderService
	overridePath       string
	metaPath           string
	customPath         string
	upstreamURL        string
	openRouterURL      string
	httpClient         *http.Client
	openRouterCache    []OpenRouterModelPricing
	openRouterCachedAt time.Time
}

// NewPricingService 创建实例，覆盖文件存放在 ~/.codex-switch/。
func NewPricingService(providerService *ProviderService) *PricingService {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	dir := filepath.Join(home, appSettingsDir)
	svc, err := modelpricing.DefaultService()
	if err != nil {
		log.Printf("pricing service init failed: %v", err)
	}
	return &PricingService{
		pricing:         svc,
		providerService: providerService,
		overridePath:    filepath.Join(dir, pricingOverrideFile),
		metaPath:        filepath.Join(dir, pricingMetaFile),
		customPath:      filepath.Join(dir, pricingCustomFile),
		upstreamURL:     pricingUpstreamURL,
		openRouterURL:   openRouterModelsURL,
		httpClient:      &http.Client{Timeout: pricingHTTPTimeout},
	}
}

// Start 启动时尝试加载已存在的覆盖文件与自定义单模型覆写；解析失败保留内置数据。
func (ps *PricingService) Start() error {
	if ps == nil || ps.pricing == nil {
		return nil
	}
	ps.loadBaseOverrideOnStart()
	ps.loadCustomOverridesOnStart()
	return nil
}

func (ps *PricingService) loadBaseOverrideOnStart() {
	data, err := os.ReadFile(ps.overridePath)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("pricing override read failed: %v", err)
		}
		return
	}
	count, err := validatePricingPayload(data)
	if err != nil {
		log.Printf("pricing override invalid, keep builtin: %v", err)
		return
	}
	meta := ps.loadMeta()
	meta.ModelCount = count
	if meta.Source == "" || meta.Source == "builtin" {
		meta.Source = "custom"
	}
	if meta.UpdatedAt == "" {
		if info, statErr := os.Stat(ps.overridePath); statErr == nil {
			meta.UpdatedAt = info.ModTime().UTC().Format(time.RFC3339)
		}
	}
	if reloadErr := ps.pricing.ReloadFromBytes(data, meta); reloadErr != nil {
		log.Printf("pricing override reload failed: %v", reloadErr)
	}
}

func (ps *PricingService) loadCustomOverridesOnStart() {
	if ps.customPath == "" {
		return
	}
	data, err := os.ReadFile(ps.customPath)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("custom pricing read failed: %v", err)
		}
		return
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return
	}
	overrides := make(map[string]modelpricing.PricingEntry)
	if err := json.Unmarshal(data, &overrides); err != nil {
		log.Printf("custom pricing parse failed: %v", err)
		return
	}
	ps.pricing.SetCustomOverrides(overrides)
}

func (ps *PricingService) Stop() error { return nil }

// GetStatus 返回当前 pricing 状态。
func (ps *PricingService) GetStatus() (PricingStatus, error) {
	return ps.statusFromService(), nil
}

// UpdateFromUpstream 从内置 URL（LiteLLM）拉取最新 JSON 并应用，同时保留用户自定义覆写。
func (ps *PricingService) UpdateFromUpstream() (PricingStatus, error) {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if ps.pricing == nil {
		return PricingStatus{}, fmt.Errorf("pricing service not initialized")
	}
	targetURL := ps.upstreamURL
	if targetURL == "" {
		targetURL = pricingUpstreamURL
	}
	ctx, cancel := context.WithTimeout(context.Background(), pricingHTTPTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return ps.statusFromService(), fmt.Errorf("build request: %w", err)
	}
	resp, err := ps.httpClient.Do(req)
	if err != nil {
		return ps.statusFromService(), fmt.Errorf("fetch upstream: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ps.statusFromService(), fmt.Errorf("upstream returned %s", resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return ps.statusFromService(), fmt.Errorf("read upstream body: %w", err)
	}
	count, err := validatePricingPayload(data)
	if err != nil {
		return ps.statusFromService(), err
	}
	meta := modelpricing.SourceMeta{
		Source:     "upstream",
		UpdatedAt:  time.Now().UTC().Format(time.RFC3339),
		FetchedURL: targetURL,
		ModelCount: count,
	}
	if err := ps.persistOverride(data, meta); err != nil {
		return ps.statusFromService(), err
	}
	if err := ps.pricing.ReloadFromBytes(data, meta); err != nil {
		return ps.statusFromService(), err
	}
	return ps.statusFromService(), nil
}

// UpdateFromFile 用本地 JSON 文件覆盖基础价格表，同时保留用户自定义覆写。
func (ps *PricingService) UpdateFromFile(path string) (PricingStatus, error) {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if ps.pricing == nil {
		return PricingStatus{}, fmt.Errorf("pricing service not initialized")
	}
	clean := strings.TrimSpace(path)
	if clean == "" {
		return ps.statusFromService(), fmt.Errorf("file path is required")
	}
	data, err := os.ReadFile(clean)
	if err != nil {
		return ps.statusFromService(), fmt.Errorf("read file: %w", err)
	}
	count, err := validatePricingPayload(data)
	if err != nil {
		return ps.statusFromService(), err
	}
	meta := modelpricing.SourceMeta{
		Source:       "custom",
		UpdatedAt:    time.Now().UTC().Format(time.RFC3339),
		ImportedPath: clean,
		ModelCount:   count,
	}
	if err := ps.persistOverride(data, meta); err != nil {
		return ps.statusFromService(), err
	}
	if err := ps.pricing.ReloadFromBytes(data, meta); err != nil {
		return ps.statusFromService(), err
	}
	return ps.statusFromService(), nil
}

// ResetToBuiltin 删除基础覆盖文件并重新加载内置数据（保留用户自定义单模型覆写）。
func (ps *PricingService) ResetToBuiltin() (PricingStatus, error) {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if ps.pricing == nil {
		return PricingStatus{}, fmt.Errorf("pricing service not initialized")
	}
	if err := os.Remove(ps.overridePath); err != nil && !os.IsNotExist(err) {
		return ps.statusFromService(), fmt.Errorf("remove override: %w", err)
	}
	if err := os.Remove(ps.metaPath); err != nil && !os.IsNotExist(err) {
		return ps.statusFromService(), fmt.Errorf("remove meta: %w", err)
	}
	if err := ps.pricing.ResetToBuiltin(); err != nil {
		return ps.statusFromService(), err
	}
	return ps.statusFromService(), nil
}

// ListUnpricedProviderModels 扫描所有已启用渠道白名单中未配置价格的模型（忽略通配符）。
func (ps *PricingService) ListUnpricedProviderModels() ([]UnpricedModelInfo, error) {
	if ps == nil || ps.pricing == nil {
		return nil, fmt.Errorf("pricing service not initialized")
	}
	if ps.providerService == nil {
		return []UnpricedModelInfo{}, nil
	}

	type acc struct {
		platforms map[string]struct{}
		providers map[string]struct{}
	}
	missing := make(map[string]*acc)

	for _, kind := range []string{"claude", "codex"} {
		providers, err := ps.providerService.LoadProviders(kind)
		if err != nil {
			return nil, fmt.Errorf("load %s providers: %w", kind, err)
		}
		for _, p := range providers {
			if !p.Enabled {
				continue
			}
			for rawModel, enabled := range p.SupportedModels {
				if !enabled {
					continue
				}
				model := strings.TrimSpace(rawModel)
				if model == "" || strings.Contains(model, "*") {
					continue
				}
				if _, _, ok := ps.pricing.LookupStrict(model); ok {
					continue
				}
				item, exists := missing[model]
				if !exists {
					item = &acc{
						platforms: make(map[string]struct{}),
						providers: make(map[string]struct{}),
					}
					missing[model] = item
				}
				item.platforms[kind] = struct{}{}
				if p.Name != "" {
					item.providers[p.Name] = struct{}{}
				}
			}
		}
	}

	result := make([]UnpricedModelInfo, 0, len(missing))
	for model, item := range missing {
		platforms := mapKeysSorted(item.platforms)
		providers := mapKeysSorted(item.providers)
		result = append(result, UnpricedModelInfo{
			Model:     model,
			Platforms: platforms,
			Providers: providers,
		})
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Model < result[j].Model
	})
	return result, nil
}

// ListCustomPricings 返回所有用户自定义覆写的模型价格，按模型名排序。
func (ps *PricingService) ListCustomPricings() ([]CustomPricingItem, error) {
	if ps == nil || ps.pricing == nil {
		return nil, fmt.Errorf("pricing service not initialized")
	}
	overrides := ps.pricing.CustomOverrides()
	result := make([]CustomPricingItem, 0, len(overrides))
	for model, entry := range overrides {
		result = append(result, CustomPricingItem{
			Model:                       model,
			InputCostPerToken:           entry.InputCostPerToken,
			OutputCostPerToken:          entry.OutputCostPerToken,
			CacheCreationInputTokenCost: entry.CacheCreationInputTokenCost,
			CacheReadInputTokenCost:     entry.CacheReadInputTokenCost,
		})
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Model < result[j].Model
	})
	return result, nil
}

// UpsertCustomPricing 新增或更新单个模型的自定义价格，并原子持久化。
func (ps *PricingService) UpsertCustomPricing(model string, entry modelpricing.PricingEntry) (PricingStatus, error) {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if ps.pricing == nil {
		return PricingStatus{}, fmt.Errorf("pricing service not initialized")
	}
	cleanModel := strings.TrimSpace(model)
	if cleanModel == "" {
		return ps.statusFromService(), fmt.Errorf("model name is required")
	}
	if err := validatePricingEntry(entry); err != nil {
		return ps.statusFromService(), err
	}

	overrides := ps.pricing.CustomOverrides()
	overrides[cleanModel] = entry
	if err := ps.persistCustomOverrides(overrides); err != nil {
		return ps.statusFromService(), err
	}
	ps.pricing.SetCustomOverrides(overrides)
	return ps.statusFromService(), nil
}

// DeleteCustomPricing 删除单个模型的自定义价格覆写。
func (ps *PricingService) DeleteCustomPricing(model string) (PricingStatus, error) {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if ps.pricing == nil {
		return PricingStatus{}, fmt.Errorf("pricing service not initialized")
	}
	cleanModel := strings.TrimSpace(model)
	if cleanModel == "" {
		return ps.statusFromService(), fmt.Errorf("model name is required")
	}

	overrides := ps.pricing.CustomOverrides()
	delete(overrides, cleanModel)
	if err := ps.persistCustomOverrides(overrides); err != nil {
		return ps.statusFromService(), err
	}
	ps.pricing.SetCustomOverrides(overrides)
	return ps.statusFromService(), nil
}

// CopyPricingFromModel 将已有价格模型的配置同步复制到目标模型（作为自定义覆写保存）。
func (ps *PricingService) CopyPricingFromModel(sourceModel string, targetModel string) (PricingStatus, error) {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if ps.pricing == nil {
		return PricingStatus{}, fmt.Errorf("pricing service not initialized")
	}
	src := strings.TrimSpace(sourceModel)
	dst := strings.TrimSpace(targetModel)
	if src == "" || dst == "" {
		return ps.statusFromService(), fmt.Errorf("source model and target model are required")
	}

	all := ps.pricing.ListAllPricing()
	entry, ok := all[src]
	if !ok {
		found, strictOK := ps.pricing.GetPricingEntry(src)
		if !strictOK || found == nil {
			return ps.statusFromService(), fmt.Errorf("source model %q not found in pricing table", src)
		}
		entry = *found
	}

	overrides := ps.pricing.CustomOverrides()
	overrides[dst] = entry
	if err := ps.persistCustomOverrides(overrides); err != nil {
		return ps.statusFromService(), err
	}
	ps.pricing.SetCustomOverrides(overrides)
	return ps.statusFromService(), nil
}

// ListAvailablePricingModels 搜索当前价格表中已有价格的模型列表，用于参考配置同步。
func (ps *PricingService) ListAvailablePricingModels(query string, limit int) ([]ModelPricingOption, error) {
	if ps == nil || ps.pricing == nil {
		return nil, fmt.Errorf("pricing service not initialized")
	}
	if limit <= 0 {
		limit = 50
	} else if limit > 200 {
		limit = 200
	}

	q := strings.ToLower(strings.TrimSpace(query))
	all := ps.pricing.ListAllPricing()
	custom := ps.pricing.CustomOverrides()

	items := make([]ModelPricingOption, 0, len(all))
	for model, entry := range all {
		if model == "sample_spec" {
			continue
		}
		_, isCustom := custom[model]
		if !isCustom && entry.InputCostPerToken == 0 && entry.OutputCostPerToken == 0 {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(model), q) {
			continue
		}
		items = append(items, ModelPricingOption{
			Model:                       model,
			IsCustom:                    isCustom,
			InputCostPerToken:           entry.InputCostPerToken,
			OutputCostPerToken:          entry.OutputCostPerToken,
			CacheCreationInputTokenCost: entry.CacheCreationInputTokenCost,
			CacheReadInputTokenCost:     entry.CacheReadInputTokenCost,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if q != "" {
			li := strings.ToLower(items[i].Model)
			lj := strings.ToLower(items[j].Model)
			iExact := li == q
			jExact := lj == q
			if iExact != jExact {
				return iExact
			}
			iPrefix := strings.HasPrefix(li, q)
			jPrefix := strings.HasPrefix(lj, q)
			if iPrefix != jPrefix {
				return iPrefix
			}
		}
		if items[i].IsCustom != items[j].IsCustom {
			return items[i].IsCustom
		}
		return items[i].Model < items[j].Model
	})

	if len(items) > limit {
		items = items[:limit]
	}
	return items, nil
}

type openRouterModelsResponse struct {
	Data []struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Pricing struct {
			Prompt          string `json:"prompt"`
			Completion      string `json:"completion"`
			InputCacheRead  string `json:"input_cache_read"`
			InputCacheWrite string `json:"input_cache_write"`
		} `json:"pricing"`
	} `json:"data"`
}

// FetchOpenRouterModels 从 OpenRouter 拉取模型价格参考列表，带短时内存缓存。
func (ps *PricingService) FetchOpenRouterModels(forceRefresh bool) ([]OpenRouterModelPricing, error) {
	ps.mu.Lock()
	if !forceRefresh && len(ps.openRouterCache) > 0 && time.Since(ps.openRouterCachedAt) < openRouterCacheTTL {
		cached := make([]OpenRouterModelPricing, len(ps.openRouterCache))
		copy(cached, ps.openRouterCache)
		ps.mu.Unlock()
		return cached, nil
	}
	targetURL := ps.openRouterURL
	if targetURL == "" {
		targetURL = openRouterModelsURL
	}
	client := ps.httpClient
	ps.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), pricingHTTPTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build openrouter request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch openrouter models: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("openrouter returned %s", resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read openrouter body: %w", err)
	}

	var parsed openRouterModelsResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("parse openrouter response: %w", err)
	}

	models := make([]OpenRouterModelPricing, 0, len(parsed.Data))
	for _, item := range parsed.Data {
		id := strings.TrimSpace(item.ID)
		if id == "" {
			continue
		}
		models = append(models, OpenRouterModelPricing{
			ID:                          id,
			Name:                        strings.TrimSpace(item.Name),
			InputCostPerToken:           parseNonNegativeFloat(item.Pricing.Prompt),
			OutputCostPerToken:          parseNonNegativeFloat(item.Pricing.Completion),
			CacheCreationInputTokenCost: parseNonNegativeFloat(item.Pricing.InputCacheWrite),
			CacheReadInputTokenCost:     parseNonNegativeFloat(item.Pricing.InputCacheRead),
		})
	}
	sort.Slice(models, func(i, j int) bool {
		return models[i].ID < models[j].ID
	})

	ps.mu.Lock()
	ps.openRouterCache = models
	ps.openRouterCachedAt = time.Now()
	result := make([]OpenRouterModelPricing, len(models))
	copy(result, models)
	ps.mu.Unlock()
	return result, nil
}

func (ps *PricingService) statusFromService() PricingStatus {
	targetURL := ps.upstreamURL
	if targetURL == "" {
		targetURL = pricingUpstreamURL
	}
	status := PricingStatus{
		UpstreamURL:  targetURL,
		OverridePath: ps.overridePath,
	}
	if ps.pricing == nil {
		status.Source = "builtin"
		return status
	}
	meta := ps.pricing.Snapshot()
	status.Source = meta.Source
	if status.Source == "" {
		status.Source = "builtin"
	}
	status.UpdatedAt = meta.UpdatedAt
	status.ModelCount = meta.ModelCount
	status.CustomCount = len(ps.pricing.CustomOverrides())
	status.FetchedURL = meta.FetchedURL
	status.ImportedPath = meta.ImportedPath
	return status
}

func (ps *PricingService) persistOverride(data []byte, meta modelpricing.SourceMeta) error {
	if err := os.MkdirAll(filepath.Dir(ps.overridePath), 0o755); err != nil {
		return fmt.Errorf("ensure dir: %w", err)
	}
	if err := writeAtomic(ps.overridePath, data, 0o644); err != nil {
		return fmt.Errorf("write override: %w", err)
	}
	metaBytes, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal meta: %w", err)
	}
	if err := writeAtomic(ps.metaPath, metaBytes, 0o644); err != nil {
		return fmt.Errorf("write meta: %w", err)
	}
	return nil
}

func (ps *PricingService) persistCustomOverrides(overrides map[string]modelpricing.PricingEntry) error {
	if ps.customPath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(ps.customPath), 0o755); err != nil {
		return fmt.Errorf("ensure custom dir: %w", err)
	}
	data, err := json.MarshalIndent(overrides, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal custom pricing: %w", err)
	}
	if err := writeAtomic(ps.customPath, data, 0o644); err != nil {
		return fmt.Errorf("write custom pricing: %w", err)
	}
	return nil
}

func (ps *PricingService) loadMeta() modelpricing.SourceMeta {
	data, err := os.ReadFile(ps.metaPath)
	if err != nil {
		return modelpricing.SourceMeta{}
	}
	var meta modelpricing.SourceMeta
	if err := json.Unmarshal(data, &meta); err != nil {
		return modelpricing.SourceMeta{}
	}
	return meta
}

func validatePricingPayload(data []byte) (int, error) {
	if len(data) == 0 {
		return 0, fmt.Errorf("empty payload")
	}
	raw := make(map[string]json.RawMessage)
	if err := json.Unmarshal(data, &raw); err != nil {
		return 0, fmt.Errorf("invalid JSON: %w", err)
	}
	if len(raw) < pricingMinEntries {
		return 0, fmt.Errorf("only %d entries, expected at least %d", len(raw), pricingMinEntries)
	}
	return len(raw), nil
}

func validatePricingEntry(entry modelpricing.PricingEntry) error {
	if entry.InputCostPerToken < 0 ||
		entry.OutputCostPerToken < 0 ||
		entry.CacheCreationInputTokenCost < 0 ||
		entry.CacheReadInputTokenCost < 0 {
		return fmt.Errorf("pricing values cannot be negative")
	}
	return nil
}

func parseNonNegativeFloat(raw string) float64 {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v < 0 {
		return 0
	}
	return v
}

func mapKeysSorted(m map[string]struct{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func writeAtomic(path string, data []byte, perm os.FileMode) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
