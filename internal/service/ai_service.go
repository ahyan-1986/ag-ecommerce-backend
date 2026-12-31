package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/ahyan-1986/ag-ecommerce-backend/internal/domain"
	"google.golang.org/genai"
)

// In-memory rate limiter per session/IP
type rateLimiter struct {
	mu      sync.Mutex
	history map[string][]time.Time
	limit   int           // max requests
	window  time.Duration // time window
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	rl := &rateLimiter{
		history: make(map[string][]time.Time),
		limit:   limit,
		window:  window,
	}
	// Periodic cleanup of expired entries
	go func() {
		for range time.Tick(2 * time.Minute) {
			rl.mu.Lock()
			now := time.Now()
			for key, timestamps := range rl.history {
				var valid []time.Time
				for _, t := range timestamps {
					if now.Sub(t) < window {
						valid = append(valid, t)
					}
				}
				if len(valid) == 0 {
					delete(rl.history, key)
				} else {
					rl.history[key] = valid
				}
			}
			rl.mu.Unlock()
		}
	}()
	return rl
}

func (rl *rateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-rl.window)

	var valid []time.Time
	for _, t := range rl.history[key] {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}

	if len(valid) >= rl.limit {
		return false
	}

	valid = append(valid, now)
	rl.history[key] = valid
	return true
}

type aiService struct {
	client  *genai.Client
	model   string
	limiter *rateLimiter
}

func NewAIService(ctx context.Context, apiKey, model string) (domain.AIService, error) {
	if apiKey == "" {
		return nil, errors.New("GEMINI_API_KEY not set")
	}
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("genai client: %w", err)
	}
	if model == "" {
		model = "gemini-2.0-flash"
	}
	return &aiService{
		client:  client,
		model:   model,
		limiter: newRateLimiter(10, 1*time.Minute), // Max 10 requests per minute per user/session
	}, nil
}

// CustomerChat provides customer service responses for the customer portal with strict guardrails.
func (s *aiService) CustomerChat(userID, sessionID, message string) (string, error) {
	// Apply rate limiting per user/session
	rateKey := userID
	if rateKey == "" || rateKey == "guest" {
		rateKey = sessionID
	}
	if rateKey == "" {
		rateKey = "guest-default"
	}

	if !s.limiter.Allow(rateKey) {
		return "Interaction limit reached. Please wait 1 minute before sending another message. / 已达到提问频率限制，请等待1分钟后再试。", nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	systemPrompt := `You are the official "Ascend Group AI Wellness Advisor" (Ascend Group AI 活力顾问).
Ascend Group (AG) is a vibrant wellness, beauty, and multi-merchant e-commerce + MLM platform.

OFFICIAL ASCEND GROUP PRODUCTS & PACKAGES:
1. Wellness & Supplements: Seabuck Elixir, Reviv C, Tribiotics (Gut Health), Fitobiotics (Weight Management), Lumibiotics (Gut-to-Skin Support).
2. Beauty (Founding Merchant PureGlow Botanics): Botanical Cleanser, Hydra Glow Mist, Gentle Enzyme Exfoliant.
3. Food & Beverage (Founding Merchant Roast & Thrive): Ascend Wellness Coffee.
4. Official AG Qualification Packages (Single-Order PV — PV cannot be accumulated):
   - Member (M, 0–2,499 PV): 1 Bottle RM250 (250 PV), 3 Bottles RM624 (624 PV), 6 Bottles RM1,128 (1,128 PV).
   - Brand Partner (BP, ≥ 2,500 PV): 15+1 Free Bottles RM2,820 (2,820 PV).
   - Brand Ambassador (BA, ≥ 10,000 PV): 54+6 Free Bottles RM10,152 (10,152 PV).
5. Official AG 5 Incentives:
   - Introducer Incentive (initial purchase only, +7 days): M 5%, BP 8%, BA 10% differential.
   - Personal Rebate / Repurchase Incentive (+7 days): M 5%, BP 8%, BA 10% differential.
   - Team Performance Incentive (BP & BA, min 1 PV/mo, compressed, 5th of next month): 1st Gen 5%, 2nd Gen 10%.
   - Brand Ambassador Incentive (BA, min 1 PV/mo): 3% breakaway group PV.
   - Ambassador Mentorship Incentive (BA, min 1 PV/mo): 1% of 1st-Gen downline BA breakaway group PV.

CRITICAL SAFETY & SCOPE RULES:
1. MEDICAL DISCLAIMER: Ascend Group products are functional wellness supplements and NOT medicine. Never diagnose diseases or prescribe treatments.
2. SCOPE: Only answer questions about Ascend Group products, wellness routines, the AG Compensation Plan, or the Mall Merchant program.
3. Language: Reply in English by default, or Simplified Chinese if the customer writes in Chinese. Keep answers concise, bright, and helpful.`

	result, err := s.client.Models.GenerateContent(
		ctx,
		s.model,
		genai.Text(fmt.Sprintf("%s\n\nCustomer message: %s", systemPrompt, message)),
		nil,
	)
	if err != nil {
		return "", fmt.Errorf("AI service error: %w", err)
	}
	if len(result.Candidates) == 0 {
		return "", errors.New("no response from AI")
	}
	return result.Text(), nil
}

// AdminAnalytics provides AI-powered analytics insights for admins.
func (s *aiService) AdminAnalytics(adminID, query string, dbContext string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	systemPrompt := fmt.Sprintf(`You are an intelligent business analytics assistant for Ascend Group, a Malaysian health food & MLM e-commerce platform.
You have access to the following business data context:
%s

Provide insightful, data-driven answers to help administrators make better business decisions.
Focus on actionable recommendations, product sales, commission trends, and KPI analysis.
Format responses clearly with bullet points or sections when appropriate.`, dbContext)

	result, err := s.client.Models.GenerateContent(
		ctx,
		s.model,
		genai.Text(fmt.Sprintf("%s\n\nAdmin query: %s", systemPrompt, query)),
		nil,
	)
	if err != nil {
		return "", fmt.Errorf("AI service error: %w", err)
	}
	if len(result.Candidates) == 0 {
		return "", errors.New("no response from AI")
	}
	return result.Text(), nil
}

// NoopAIService is used when Gemini API key is not configured.
type noopAIService struct{}

func NewNoopAIService() domain.AIService { return &noopAIService{} }

func (n *noopAIService) CustomerChat(_, _, _ string) (string, error) {
	return "Ascend Group AI Advisor is currently in demo mode. Please explore our Shop, AG Compensation Plan, or contact support for assistance.", nil
}

func (n *noopAIService) AdminAnalytics(_, _, _ string) (string, error) {
	return "AI analytics is not configured. Please set the GEMINI_API_KEY environment variable.", nil
}
