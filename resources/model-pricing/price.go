package modelpricing

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

//go:embed model_prices_and_context_window.json
var pricingFile []byte

var (
	defaultOnce    sync.Once
	defaultService *Service
	defaultErr     error
	nameReplacer   = strings.NewReplacer("-", "", "_", "", ".", "", ":", "", "/", "", " ", "")
)

// SourceMeta 描述当前定价数据的来源元信息。
type SourceMeta struct {
	Source       string `json:"source"`
	UpdatedAt    string `json:"updated_at"`
	FetchedURL   string `json:"fetched_url,omitempty"`
	ImportedPath string `json:"imported_path,omitempty"`
	ModelCount   int    `json:"model_count"`
}

// Service 提供模型价格相关的计算能力。
type Service struct {
	mu           sync.RWMutex
	baseMap      map[string]*PricingEntry
	customMap    map[string]*PricingEntry
	pricingMap   map[string]*PricingEntry
	normalized   map[string]string
	ephemeral1h  map[string]float64
	longContexts map[string]LongContextPricing
	meta         SourceMeta
}

// PricingEntry 映射 JSON 内的字段。
type PricingEntry struct {
	InputCostPerToken                   float64 `json:"input_cost_per_token"`
	OutputCostPerToken                  float64 `json:"output_cost_per_token"`
	CacheCreationInputTokenCost         float64 `json:"cache_creation_input_token_cost"`
	CacheCreationInputTokenCostAbove1Hr float64 `json:"cache_creation_input_token_cost_above_1hr"`
	CacheCreationInputTokenCostAbove200 float64 `json:"cache_creation_input_token_cost_above_200k_tokens"`
	CacheReadInputTokenCost             float64 `json:"cache_read_input_token_cost"`
	InputCostPerTokenAbove200k          float64 `json:"input_cost_per_token_above_200k_tokens"`
	InputCostPerTokenAbove128k          float64 `json:"input_cost_per_token_above_128k_tokens"`
	OutputCostPerTokenAbove200k         float64 `json:"output_cost_per_token_above_200k_tokens"`
}

// UsageSnapshot 描述一次请求的 token 用量。
type UsageSnapshot struct {
	InputTokens       int
	OutputTokens      int
	CacheCreateTokens int
	CacheReadTokens   int
	CacheCreation     *CacheCreationDetail
}

// CacheCreationDetail 细分缓存创建 tokens。
type CacheCreationDetail struct {
	Ephemeral5mTokens int
	Ephemeral1hTokens int
}

// CostBreakdown 表示一次费用计算的结果。
type CostBreakdown struct {
	InputCost       float64 `json:"input_cost"`
	OutputCost      float64 `json:"output_cost"`
	CacheCreateCost float64 `json:"cache_create_cost"`
	CacheReadCost   float64 `json:"cache_read_cost"`
	Ephemeral5mCost float64 `json:"ephemeral_5m_cost"`
	Ephemeral1hCost float64 `json:"ephemeral_1h_cost"`
	TotalCost       float64 `json:"total_cost"`
	HasPricing      bool    `json:"has_pricing"`
	IsLongContext   bool    `json:"is_long_context"`
}

// LongContextPricing 描述 1M 上下文模型的单价。
type LongContextPricing struct {
	Input  float64
	Output float64
}

// BuiltinPricingBytes 返回编译期内嵌的 JSON 字节，用于 PricingService 复位。
func BuiltinPricingBytes() []byte {
	return pricingFile
}

// DefaultService 返回单例。
func DefaultService() (*Service, error) {
	defaultOnce.Do(func() {
		defaultService, defaultErr = NewService()
	})
	return defaultService, defaultErr
}

// NewService 从嵌入的 JSON 创建服务实例。
func NewService() (*Service, error) {
	pricing, _, err := parsePricing(pricingFile)
	if err != nil {
		return nil, err
	}
	svc := &Service{
		baseMap:      pricing,
		customMap:    make(map[string]*PricingEntry),
		ephemeral1h:  buildEphemeral1hPricing(),
		longContexts: buildLongContextPricing(),
		meta: SourceMeta{
			Source:     "builtin",
			ModelCount: len(pricing),
		},
	}
	svc.rebuildMergedLocked()
	return svc, nil
}

// parsePricing 把 JSON 字节解析成内部映射。
func parsePricing(data []byte) (map[string]*PricingEntry, map[string]string, error) {
	raw := make(map[string]PricingEntry)
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, nil, fmt.Errorf("parse pricing file: %w", err)
	}
	pricing := make(map[string]*PricingEntry, len(raw))
	normalized := make(map[string]string, len(raw))
	for key, entry := range raw {
		item := entry
		ensureCachePricing(&item)
		pricing[key] = &item
		norm := normalizeName(key)
		if _, exists := normalized[norm]; !exists {
			normalized[norm] = key
		}
	}
	return pricing, normalized, nil
}

// rebuildMergedLocked 将基础价格表与用户自定义覆写合并为运行时查找表。
// 调用方需持有 s.mu 写锁。
func (s *Service) rebuildMergedLocked() {
	total := len(s.baseMap) + len(s.customMap)
	merged := make(map[string]*PricingEntry, total)
	normalized := make(map[string]string, total)

	for key, entry := range s.baseMap {
		merged[key] = entry
		norm := normalizeName(key)
		if _, exists := normalized[norm]; !exists {
			normalized[norm] = key
		}
	}
	// 自定义覆写优先于基础价格表
	for key, entry := range s.customMap {
		merged[key] = entry
		norm := normalizeName(key)
		normalized[norm] = key
	}

	s.pricingMap = merged
	s.normalized = normalized
}

// ReloadFromBytes 用新的 JSON 数据替换基础映射并保留自定义覆写，校验失败时不修改任何状态。
func (s *Service) ReloadFromBytes(data []byte, meta SourceMeta) error {
	if s == nil {
		return fmt.Errorf("nil service")
	}
	pricing, _, err := parsePricing(data)
	if err != nil {
		return err
	}
	if meta.ModelCount == 0 {
		meta.ModelCount = len(pricing)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.baseMap = pricing
	s.meta = meta
	s.rebuildMergedLocked()
	return nil
}

// SetCustomOverrides 替换用户自定义模型价格覆写层并重新合并查找表。
func (s *Service) SetCustomOverrides(overrides map[string]PricingEntry) {
	if s == nil {
		return
	}
	next := make(map[string]*PricingEntry, len(overrides))
	for rawKey, entry := range overrides {
		key := strings.TrimSpace(rawKey)
		if key == "" {
			continue
		}
		item := entry
		ensureCachePricing(&item)
		next[key] = &item
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.customMap = next
	s.rebuildMergedLocked()
}

// CustomOverrides 返回当前自定义模型价格覆写的副本。
func (s *Service) CustomOverrides() map[string]PricingEntry {
	if s == nil {
		return map[string]PricingEntry{}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make(map[string]PricingEntry, len(s.customMap))
	for key, entry := range s.customMap {
		if entry != nil {
			result[key] = *entry
		}
	}
	return result
}

// LookupStrict 按精确与规范化规则查找模型价格，不走宽松子串兜底，用于判定模型是否明确配置了价格。
func (s *Service) LookupStrict(model string) (string, *PricingEntry, bool) {
	if s == nil || strings.TrimSpace(model) == "" {
		return "", nil, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	key, entry, ok := s.lookupStrictLocked(strings.TrimSpace(model))
	if !ok || entry == nil {
		return "", nil, false
	}
	copyEntry := *entry
	return key, &copyEntry, true
}

// GetPricingEntry 返回指定模型的价格条目副本（严格匹配）。
func (s *Service) GetPricingEntry(model string) (*PricingEntry, bool) {
	_, entry, ok := s.LookupStrict(model)
	return entry, ok
}

// ListAllPricing 返回当前生效的全部模型价格快照（基础表叠加自定义覆写）。
func (s *Service) ListAllPricing() map[string]PricingEntry {
	if s == nil {
		return map[string]PricingEntry{}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make(map[string]PricingEntry, len(s.pricingMap))
	for key, entry := range s.pricingMap {
		if entry != nil {
			result[key] = *entry
		}
	}
	return result
}

// ResetToBuiltin 重新加载内嵌 JSON 并把元信息重置为 builtin。
func (s *Service) ResetToBuiltin() error {
	return s.ReloadFromBytes(pricingFile, SourceMeta{Source: "builtin"})
}

// Snapshot 返回当前来源元信息的快照。
func (s *Service) Snapshot() SourceMeta {
	if s == nil {
		return SourceMeta{}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.meta
}

// CalculateCost 根据模型与 token 用量返回费用明细（美元）。
func (s *Service) CalculateCost(model string, usage UsageSnapshot) CostBreakdown {
	if s == nil || model == "" {
		return CostBreakdown{}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, hasPricing := s.getPricingLocked(model)
	breakdown := CostBreakdown{HasPricing: hasPricing}
	if entry == nil && !strings.Contains(strings.ToLower(model), "[1m]") {
		return breakdown
	}
	longTier, useLong := s.longContextTierLocked(model, usage)
	if entry == nil {
		entry = &PricingEntry{}
	}
	if useLong {
		breakdown.IsLongContext = true
		breakdown.InputCost = float64(usage.InputTokens) * longTier.Input
		breakdown.OutputCost = float64(usage.OutputTokens) * longTier.Output
	} else {
		breakdown.InputCost = float64(usage.InputTokens) * entry.InputCostPerToken
		breakdown.OutputCost = float64(usage.OutputTokens) * entry.OutputCostPerToken
	}
	cacheCreateTokens, cache1hTokens := resolveCacheTokens(usage)
	cache5mCost := float64(cacheCreateTokens) * entry.CacheCreationInputTokenCost
	cache1hCost := float64(cache1hTokens) * s.getEphemeral1hPricingLocked(model)
	breakdown.Ephemeral5mCost = cache5mCost
	breakdown.Ephemeral1hCost = cache1hCost
	breakdown.CacheCreateCost = cache5mCost + cache1hCost
	breakdown.CacheReadCost = float64(usage.CacheReadTokens) * entry.CacheReadInputTokenCost
	breakdown.TotalCost = breakdown.InputCost + breakdown.OutputCost + breakdown.CacheCreateCost + breakdown.CacheReadCost
	if breakdown.TotalCost > 0 {
		breakdown.HasPricing = true
	}
	return breakdown
}

func (s *Service) lookupStrictLocked(model string) (string, *PricingEntry, bool) {
	if model == "" {
		return "", nil, false
	}
	if entry, ok := s.pricingMap[model]; ok {
		return model, entry, true
	}
	if model == "gpt-5-codex" {
		if entry, ok := s.pricingMap["gpt-5"]; ok {
			return "gpt-5", entry, true
		}
	}
	withoutRegion := stripRegionPrefix(model)
	if entry, ok := s.pricingMap[withoutRegion]; ok {
		return withoutRegion, entry, true
	}
	withoutProvider := strings.TrimPrefix(withoutRegion, "anthropic.")
	if entry, ok := s.pricingMap[withoutProvider]; ok {
		return withoutProvider, entry, true
	}
	normalizedTarget := normalizeName(model)
	if key, ok := s.normalized[normalizedTarget]; ok {
		return key, s.pricingMap[key], true
	}
	return "", nil, false
}

func (s *Service) getPricingLocked(model string) (*PricingEntry, bool) {
	if _, entry, ok := s.lookupStrictLocked(model); ok {
		return entry, true
	}
	normalizedTarget := normalizeName(model)
	if normalizedTarget == "" {
		return nil, false
	}
	for key, entry := range s.pricingMap {
		normKey := normalizeName(key)
		if strings.Contains(normKey, normalizedTarget) || strings.Contains(normalizedTarget, normKey) {
			return entry, true
		}
	}
	return nil, false
}

func (s *Service) longContextTierLocked(model string, usage UsageSnapshot) (LongContextPricing, bool) {
	totalInput := usage.InputTokens + usage.CacheCreateTokens + usage.CacheReadTokens
	if strings.Contains(strings.ToLower(model), "[1m]") && totalInput > 200000 && len(s.longContexts) > 0 {
		if tier, ok := s.longContexts[model]; ok {
			return tier, true
		}
		for _, tier := range s.longContexts {
			return tier, true
		}
	}
	return LongContextPricing{}, false
}

func (s *Service) getEphemeral1hPricingLocked(model string) float64 {
	if price, ok := s.ephemeral1h[model]; ok {
		return price
	}
	name := strings.ToLower(model)
	switch {
	case strings.Contains(name, "opus"):
		return 0.00003
	case strings.Contains(name, "sonnet"):
		return 0.000006
	case strings.Contains(name, "haiku"):
		return 0.0000016
	default:
		return 0
	}
}

func ensureCachePricing(entry *PricingEntry) {
	if entry == nil {
		return
	}
	if entry.CacheCreationInputTokenCost == 0 && entry.InputCostPerToken > 0 {
		entry.CacheCreationInputTokenCost = entry.InputCostPerToken * 1.25
	}
	if entry.CacheReadInputTokenCost == 0 && entry.InputCostPerToken > 0 {
		entry.CacheReadInputTokenCost = entry.InputCostPerToken * 0.1
	}
}

func stripRegionPrefix(name string) string {
	for _, prefix := range []string{"us.", "eu.", "apac."} {
		if strings.HasPrefix(strings.ToLower(name), prefix) {
			return name[len(prefix):]
		}
	}
	return name
}

func normalizeName(name string) string {
	return nameReplacer.Replace(strings.ToLower(name))
}

func resolveCacheTokens(usage UsageSnapshot) (fiveMin int, oneHour int) {
	if usage.CacheCreation == nil {
		return usage.CacheCreateTokens, 0
	}
	five := usage.CacheCreation.Ephemeral5mTokens
	one := usage.CacheCreation.Ephemeral1hTokens
	remaining := usage.CacheCreateTokens - five - one
	if remaining > 0 {
		five += remaining
	}
	if five < 0 {
		five = 0
	}
	if one < 0 {
		one = 0
	}
	return five, one
}

func buildEphemeral1hPricing() map[string]float64 {
	return map[string]float64{
		"claude-opus-4-1":            0.00003,
		"claude-opus-4-1-20250805":   0.00003,
		"claude-opus-4":              0.00003,
		"claude-opus-4-20250514":     0.00003,
		"claude-3-opus":              0.00003,
		"claude-3-opus-latest":       0.00003,
		"claude-3-opus-20240229":     0.00003,
		"claude-3-5-sonnet":          0.000006,
		"claude-3-5-sonnet-latest":   0.000006,
		"claude-3-5-sonnet-20241022": 0.000006,
		"claude-3-5-sonnet-20240620": 0.000006,
		"claude-3-sonnet":            0.000006,
		"claude-3-sonnet-20240307":   0.000006,
		"claude-sonnet-3":            0.000006,
		"claude-sonnet-3-5":          0.000006,
		"claude-sonnet-3-7":          0.000006,
		"claude-sonnet-4":            0.000006,
		"claude-sonnet-4-20250514":   0.000006,
		"claude-3-5-haiku":           0.0000016,
		"claude-3-5-haiku-latest":    0.0000016,
		"claude-3-5-haiku-20241022":  0.0000016,
		"claude-3-haiku":             0.0000016,
		"claude-3-haiku-20240307":    0.0000016,
		"claude-haiku-3":             0.0000016,
		"claude-haiku-3-5":           0.0000016,
	}
}

func buildLongContextPricing() map[string]LongContextPricing {
	return map[string]LongContextPricing{
		"claude-sonnet-4-20250514[1m]": {
			Input:  0.000006,
			Output: 0.0000225,
		},
	}
}
