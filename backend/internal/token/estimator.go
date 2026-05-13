package token

import (
	"ai-workflow-workbench/backend/internal/dto"
	"strings"

	tiktoken "github.com/pkoukk/tiktoken-go"
)

type modelPrice struct {
	InputPerMillionUSD  float64
	OutputPerMillionUSD float64
}

var prices = map[string]modelPrice{
	"gpt-4o":        {InputPerMillionUSD: 2.50, OutputPerMillionUSD: 10.00},
	"gpt-4o-mini":   {InputPerMillionUSD: 0.15, OutputPerMillionUSD: 0.60},
	"gpt-4.1":       {InputPerMillionUSD: 2.00, OutputPerMillionUSD: 8.00},
	"gpt-4.1-mini":  {InputPerMillionUSD: 0.40, OutputPerMillionUSD: 1.60},
	"gpt-4.1-nano":  {InputPerMillionUSD: 0.10, OutputPerMillionUSD: 0.40},
	"deepseek-chat": {InputPerMillionUSD: 0.27, OutputPerMillionUSD: 1.10},
}

func Estimate(req dto.TokenEstimateRequest) (dto.TokenEstimateResponse, error) {
	inputTokens, err := countChatTokens(req.Model, req.Messages)
	if err != nil {
		return dto.TokenEstimateResponse{}, err
	}
	taskType := strings.TrimSpace(req.TaskType)
	if taskType == "" {
		taskType = "custom"
	}
	outputRange := outputRangeForTask(taskType)
	totalRange := dto.TokenRange{Min: inputTokens + outputRange.Min, Max: inputTokens + outputRange.Max}
	resp := dto.TokenEstimateResponse{
		Model:            req.Model,
		TaskType:         taskType,
		InputTokens:      inputTokens,
		OutputTokenRange: outputRange,
		TotalTokenRange:  totalRange,
		PricingNote:      "费用为内置价格表粗略估算；未知模型不返回费用。",
	}
	if price, ok := priceForModel(req.Model); ok {
		resp.EstimatedCost = &dto.EstimatedCost{
			MinUSD: roundUSD(cost(inputTokens, outputRange.Min, price)),
			MaxUSD: roundUSD(cost(inputTokens, outputRange.Max, price)),
		}
	}
	return resp, nil
}

func countChatTokens(model string, messages []dto.TokenEstimateMessage) (int, error) {
	enc, err := tiktoken.EncodingForModel(model)
	if err != nil {
		enc, err = tiktoken.GetEncoding("cl100k_base")
		if err != nil {
			return 0, err
		}
	}
	total := 2
	for _, msg := range messages {
		total += 4
		total += len(enc.Encode(msg.Role, nil, nil))
		total += len(enc.Encode(msg.Content, nil, nil))
	}
	return total, nil
}

func outputRangeForTask(taskType string) dto.TokenRange {
	switch strings.ToLower(strings.TrimSpace(taskType)) {
	case "workflow_analyze", "requirement_analysis", "planning":
		return dto.TokenRange{Min: 800, Max: 2200}
	case "node_decompose", "decompose":
		return dto.TokenRange{Min: 500, Max: 1500}
	case "code_generation", "vibe_coding":
		return dto.TokenRange{Min: 1500, Max: 6000}
	case "video_script_generation", "video_script":
		return dto.TokenRange{Min: 800, Max: 2600}
	case "image_prompt_generation", "image_prompt":
		return dto.TokenRange{Min: 500, Max: 1800}
	case "test_case_generation", "test_case":
		return dto.TokenRange{Min: 900, Max: 3200}
	case "review", "summary":
		return dto.TokenRange{Min: 400, Max: 1400}
	default:
		return dto.TokenRange{Min: 500, Max: 2000}
	}
}

func priceForModel(model string) (modelPrice, bool) {
	normalized := strings.ToLower(strings.TrimSpace(model))
	if price, ok := prices[normalized]; ok {
		return price, true
	}
	for prefix, price := range prices {
		if strings.HasPrefix(normalized, prefix) {
			return price, true
		}
	}
	return modelPrice{}, false
}

func cost(inputTokens int, outputTokens int, price modelPrice) float64 {
	return float64(inputTokens)/1_000_000*price.InputPerMillionUSD + float64(outputTokens)/1_000_000*price.OutputPerMillionUSD
}

func roundUSD(v float64) float64 {
	return float64(int(v*1_000_000+0.5)) / 1_000_000
}
