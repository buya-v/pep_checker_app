package services

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type AIService struct {
	geminiClient *genai.Client
	openaiAPIKey string
}

func NewAIService() *AIService {
	service := &AIService{}

	// Initialize Gemini client if API key is available
	geminiAPIKey := os.Getenv("GEMINI_API_KEY")
	if geminiAPIKey != "" {
		ctx := context.Background()
		client, err := genai.NewClient(ctx, option.WithAPIKey(geminiAPIKey))
		if err == nil {
			service.geminiClient = client
		}
	}

	service.openaiAPIKey = os.Getenv("OPENAI_API_KEY")
	return service
}

type AISearchPEPsRequest struct {
	CountryID string `json:"country_id"`
	CountryName string `json:"country_name"`
	Position   string `json:"position"`
	Year       string `json:"year"`
	Provider   string `json:"provider"` // "gemini" or "openai"
	Model      string `json:"model"`
}

type AISearchPEPsResponse struct {
	PEPs []AISearchPEPResult `json:"peps"`
}

type AISearchPEPResult struct {
	Name         string `json:"name"`
	SpecificTitle string `json:"specific_title"`
	StartYear    *int   `json:"start_year"`
	EndYear      *int   `json:"end_year"`
	BirthYear    *int   `json:"birth_year"`
	Notes        string `json:"notes"`
}

type AISearchPositionsRequest struct {
	CountryID   string `json:"country_id"`
	CountryName string `json:"country_name"`
	Year        string `json:"year"`
	Provider    string `json:"provider"`
	Model       string `json:"model"`
}

type AISearchPositionsResponse struct {
	Positions []AISearchPositionResult `json:"positions"`
}

type AISearchPositionResult struct {
	PositionTitle string `json:"position_title"`
	Category      string `json:"category"`
	Notes         string `json:"notes"`
}

func (s *AIService) SearchPEPs(req AISearchPEPsRequest) (*AISearchPEPsResponse, error) {
	// Default to gemini if provider is not specified
	if req.Provider == "" {
		req.Provider = "gemini"
	}
	
	if req.Provider == "gemini" {
		return s.searchPEPsWithGemini(req)
	} else if req.Provider == "openai" {
		return s.searchPEPsWithOpenAI(req)
	}
	return nil, fmt.Errorf("unsupported AI provider: %s", req.Provider)
}

func (s *AIService) searchPEPsWithGemini(req AISearchPEPsRequest) (*AISearchPEPsResponse, error) {
	if s.geminiClient == nil {
		return nil, fmt.Errorf("Gemini API key not configured. Please set GEMINI_API_KEY environment variable")
	}

	modelName := req.Model
	if modelName == "" {
		modelName = "gemini-2.5-flash"
	}

	model := s.geminiClient.GenerativeModel(modelName)
	prompt := s.buildPEPListSearchPrompt(req)

	ctx := context.Background()
	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, fmt.Errorf("Gemini API error: %w", err)
	}

	responseText := extractTextFromResponse(resp)
	return s.parsePEPsResponse(responseText)
}

func (s *AIService) searchPEPsWithOpenAI(req AISearchPEPsRequest) (*AISearchPEPsResponse, error) {
	if s.openaiAPIKey == "" {
		return nil, fmt.Errorf("OpenAI API key not configured")
	}

	// OpenAI implementation would go here
	// For now, return error as OpenAI Go SDK integration needs to be implemented
	return nil, fmt.Errorf("OpenAI integration not yet implemented")
}

func (s *AIService) SearchPositions(req AISearchPositionsRequest) (*AISearchPositionsResponse, error) {
	// Default to gemini if provider is not specified
	if req.Provider == "" {
		req.Provider = "gemini"
	}
	
	if req.Provider == "gemini" {
		return s.searchPositionsWithGemini(req)
	} else if req.Provider == "openai" {
		return s.searchPositionsWithOpenAI(req)
	}
	return nil, fmt.Errorf("unsupported AI provider: %s", req.Provider)
}

func (s *AIService) searchPositionsWithGemini(req AISearchPositionsRequest) (*AISearchPositionsResponse, error) {
	if s.geminiClient == nil {
		return nil, fmt.Errorf("Gemini API key not configured. Please set GEMINI_API_KEY environment variable")
	}

	modelName := req.Model
	if modelName == "" {
		modelName = "gemini-2.5-flash"
	}

	model := s.geminiClient.GenerativeModel(modelName)
	prompt := s.buildPositionSearchPrompt(req)

	ctx := context.Background()
	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, fmt.Errorf("Gemini API error: %w", err)
	}

	responseText := extractTextFromResponse(resp)
	return s.parsePositionsResponse(responseText)
}

func (s *AIService) searchPositionsWithOpenAI(req AISearchPositionsRequest) (*AISearchPositionsResponse, error) {
	return nil, fmt.Errorf("OpenAI integration not yet implemented")
}

func (s *AIService) buildPEPListSearchPrompt(req AISearchPEPsRequest) string {
	return fmt.Sprintf(`Please act as a compliance research expert. Find a list of individuals who held the position of '%s' in the country '%s' during the period %s.

Provide the response as a single, clean JSON object with a key 'peps', which is an array of objects. Each object must have the following keys:
- "name": (string) The full name of the person.
- "specific_title": (string) Their specific title or role during that period (e.g., "Prime Minister", "Minister of Finance").
- "start_year": (integer) The year the person started this specific position.
- "end_year": (integer or null) The year the person ended this specific position. If they are still in the position, return null.
- "birth_year": (integer or null) The year of birth of the person. Return null if not found.
- "notes": (string) A brief note about their tenure or significance.

CRITICAL FORMATTING RULE FOR 'name' FIELD:
If the country is Mongolia, the name MUST be in the format 'Эцэг/эхийн нэр Өөрийн нэр (Firstname Surname)'.
You must expand any initials. For example:
  - If you find 'Д. Ганзориг (D. Ganzorig)', you must research and return the full name like 'Дамдин Ганзориг (Ganzorig Damdin)'.
  - If you find 'Ухнаа Хүрэлсүх (Khurelsukh Ukhnaa)', this format is correct.
For all other countries, provide the name as commonly written.

If you cannot find any information, return a JSON object with an empty 'peps' array.`, req.Position, req.CountryName, req.Year)
}

func (s *AIService) buildPositionSearchPrompt(req AISearchPositionsRequest) string {
	validCategories := []string{
		"head_state", "parliament", "governor", "judicial", "central_bank_board",
		"diplomat_military", "state_enterprise", "party_official",
		"intl_director", "intl_board", "intl_senior", "other",
	}

	return fmt.Sprintf(`Please act as a legal and compliance expert specializing in Anti-Money Laundering (AML) regulations.

Your task is to identify key Politically Exposed Person (PEP) positions for the country of '%s' for the year %s.

Provide the response as a single, clean JSON object with a key 'positions', which is an array of objects. Each object must have the following keys:
- "position_title": (string) The specific, official title of the position (e.g., "Minister of Finance", "Chief Justice of the Supreme Court").
- "category": (string) The most appropriate category for this position from the following list: %s. You MUST use one of these exact values.
- "notes": (string) A brief explanation of why this position is considered a PEP role (e.g., "Controls national budget," "Highest judicial authority").

Focus on the most senior and influential roles in the executive, legislative, judicial, military, and state-owned enterprise sectors.

If you cannot find any information, return a JSON object with an empty 'positions' array.`, req.CountryName, req.Year, strings.Join(validCategories, ", "))
}

func (s *AIService) parsePEPsResponse(responseText string) (*AISearchPEPsResponse, error) {
	// Clean the response
	responseText = strings.TrimSpace(responseText)
	responseText = strings.TrimPrefix(responseText, "```json")
	responseText = strings.TrimPrefix(responseText, "```")
	responseText = strings.TrimSpace(responseText)

	var response AISearchPEPsResponse
	if err := json.Unmarshal([]byte(responseText), &response); err != nil {
		return nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	return &response, nil
}

func (s *AIService) parsePositionsResponse(responseText string) (*AISearchPositionsResponse, error) {
	// Clean the response - remove markdown code blocks
	responseText = strings.TrimSpace(responseText)
	
	// Remove markdown code block markers
	responseText = strings.TrimPrefix(responseText, "```json")
	responseText = strings.TrimPrefix(responseText, "```")
	responseText = strings.TrimSuffix(responseText, "```")
	responseText = strings.TrimSpace(responseText)
	
	// Try to extract JSON if it's wrapped in other text
	if idx := strings.Index(responseText, "{"); idx > 0 {
		responseText = responseText[idx:]
	}
	if idx := strings.LastIndex(responseText, "}"); idx >= 0 && idx < len(responseText)-1 {
		responseText = responseText[:idx+1]
	}

	var response AISearchPositionsResponse
	if err := json.Unmarshal([]byte(responseText), &response); err != nil {
		preview := responseText
		if len(preview) > 200 {
			preview = preview[:200] + "..."
		}
		return nil, fmt.Errorf("failed to parse AI response: %w. Response preview: %s", err, preview)
	}

	return &response, nil
}

func extractTextFromResponse(resp *genai.GenerateContentResponse) string {
	if len(resp.Candidates) == 0 {
		return ""
	}
	if len(resp.Candidates[0].Content.Parts) == 0 {
		return ""
	}
	part := resp.Candidates[0].Content.Parts[0]
	if text, ok := part.(genai.Text); ok {
		return string(text)
	}
	return ""
}

