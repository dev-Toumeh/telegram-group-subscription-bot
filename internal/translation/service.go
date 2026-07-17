package translation

import (
	"context"
	"fmt"
	"strings"

	translate "cloud.google.com/go/translate/apiv3"
	"cloud.google.com/go/translate/apiv3/translatepb"
)

type Result struct {
	DetectedLanguage string
	Values           map[string]string
}

type Service interface {
	Translate(ctx context.Context, source string, targetLanguages []string) (Result, error)
	Close() error
}

type GoogleService struct {
	client  *translate.TranslationClient
	project string
}

func NewGoogleService(ctx context.Context, project string) (*GoogleService, error) {
	project = strings.TrimSpace(project)
	if project == "" {
		return nil, fmt.Errorf("GOOGLE_CLOUD_PROJECT is required")
	}
	client, err := translate.NewTranslationClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("create Google Translation client: %w", err)
	}
	return &GoogleService{client: client, project: project}, nil
}

func (s *GoogleService) Translate(ctx context.Context, source string, targetLanguages []string) (Result, error) {
	source = strings.TrimSpace(source)
	if source == "" {
		return Result{}, fmt.Errorf("description cannot be empty")
	}
	result := Result{Values: make(map[string]string, len(targetLanguages))}
	for _, target := range targetLanguages {
		target = strings.ToLower(strings.TrimSpace(target))
		response, err := s.client.TranslateText(ctx, &translatepb.TranslateTextRequest{
			Parent:             fmt.Sprintf("projects/%s/locations/global", s.project),
			Contents:           []string{source},
			MimeType:           "text/plain",
			TargetLanguageCode: target,
		})
		if err != nil {
			return Result{}, fmt.Errorf("translate description to %s: %w", target, err)
		}
		translations := response.GetTranslations()
		if len(translations) != 1 || strings.TrimSpace(translations[0].GetTranslatedText()) == "" {
			return Result{}, fmt.Errorf("translate description to %s: empty response", target)
		}
		result.Values[target] = translations[0].GetTranslatedText()
		if result.DetectedLanguage == "" {
			result.DetectedLanguage = translations[0].GetDetectedLanguageCode()
		}
	}
	return result, nil
}

func (s *GoogleService) Close() error {
	if s == nil || s.client == nil {
		return nil
	}
	return s.client.Close()
}
