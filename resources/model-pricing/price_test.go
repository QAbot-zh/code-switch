package modelpricing

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-12
}

func TestCustomOverridesPriorityAndPersistenceAcrossReload(t *testing.T) {
	svc, err := NewService()
	if err != nil {
		t.Fatalf("NewService() error: %v", err)
	}

	// 自定义新增一个不存在于内置表的模型，并覆写一个已有模型
	svc.SetCustomOverrides(map[string]PricingEntry{
		"my-custom-model-v1": {
			InputCostPerToken:  0.000002,
			OutputCostPerToken: 0.000008,
		},
		"gpt-4o": {
			InputCostPerToken:  0.000009,
			OutputCostPerToken: 0.000018,
		},
	})

	// 1. 验证严格查询命中自定义新增模型，并自动补全默认缓存单价
	key, entry, ok := svc.LookupStrict("my-custom-model-v1")
	if !ok || key != "my-custom-model-v1" || entry == nil {
		t.Fatalf("expected LookupStrict hit for my-custom-model-v1, got ok=%v key=%q", ok, key)
	}
	if !almostEqual(entry.CacheCreationInputTokenCost, 0.000002*1.25) {
		t.Errorf("expected default cache create cost = %v, got %v", 0.000002*1.25, entry.CacheCreationInputTokenCost)
	}
	if !almostEqual(entry.CacheReadInputTokenCost, 0.000002*0.1) {
		t.Errorf("expected default cache read cost = %v, got %v", 0.000002*0.1, entry.CacheReadInputTokenCost)
	}

	// 2. 验证覆写已有模型时，CalculateCost 采用自定义价格
	cost := svc.CalculateCost("gpt-4o", UsageSnapshot{InputTokens: 1_000_000, OutputTokens: 1_000_000})
	if !almostEqual(cost.InputCost, 9.0) || !almostEqual(cost.OutputCost, 18.0) {
		t.Errorf("expected overridden gpt-4o cost (9, 18), got (%v, %v)", cost.InputCost, cost.OutputCost)
	}

	// 3. ReloadFromBytes 后自定义覆写仍然保留
	newBase := []byte(`{"base-only-model":{"input_cost_per_token":0.000001,"output_cost_per_token":0.000002}}`)
	if err := svc.ReloadFromBytes(newBase, SourceMeta{Source: "upstream", ModelCount: 1}); err != nil {
		t.Fatalf("ReloadFromBytes() error: %v", err)
	}
	if _, _, ok := svc.LookupStrict("base-only-model"); !ok {
		t.Errorf("expected base-only-model after reload")
	}
	if _, _, ok := svc.LookupStrict("my-custom-model-v1"); !ok {
		t.Errorf("expected custom override my-custom-model-v1 to survive ReloadFromBytes")
	}
	if _, entry, ok := svc.LookupStrict("gpt-4o"); !ok || !almostEqual(entry.InputCostPerToken, 0.000009) {
		t.Errorf("expected custom override gpt-4o to survive ReloadFromBytes")
	}

	// 4. 清空自定义覆写后，my-custom-model-v1 消失
	svc.SetCustomOverrides(nil)
	if _, _, ok := svc.LookupStrict("my-custom-model-v1"); ok {
		t.Errorf("expected my-custom-model-v1 to be removed after clearing custom overrides")
	}
}

func TestLookupStrictDoesNotFalseMatchSubstring(t *testing.T) {
	svc, err := NewService()
	if err != nil {
		t.Fatalf("NewService() error: %v", err)
	}

	// 使用最小基础表，仅包含短 key "o1" 与标准 key "claude-sonnet-4"
	base := []byte(`{
		"o1": {"input_cost_per_token": 0.000015, "output_cost_per_token": 0.00006},
		"claude-sonnet-4": {"input_cost_per_token": 0.000003, "output_cost_per_token": 0.000015}
	}`)
	if err := svc.ReloadFromBytes(base, SourceMeta{Source: "upstream", ModelCount: 2}); err != nil {
		t.Fatalf("ReloadFromBytes() error: %v", err)
	}

	// 包含 "o1" 子串的新模型不应被 LookupStrict 误判为已配置价格
	if key, _, ok := svc.LookupStrict("my-brand-new-o1-preview-999"); ok {
		t.Errorf("expected LookupStrict miss for substring-only model, got hit %q", key)
	}

	// 规范化匹配与区域/vendor前缀应命中
	for _, m := range []string{"claude-sonnet-4", "us.claude-sonnet-4", "us.anthropic.claude-sonnet-4", "Claude_Sonnet_4"} {
		if _, _, ok := svc.LookupStrict(m); !ok {
			t.Errorf("expected LookupStrict hit for %q", m)
		}
	}
}
