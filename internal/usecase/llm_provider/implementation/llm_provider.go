package implementation

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"gopkg.in/guregu/null.v4"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/mask"
	providerrp "github.com/miqdadyyy/reviewly/internal/repository/provider"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	llm "github.com/miqdadyyy/reviewly/internal/services/llm"
	llm_provideruc "github.com/miqdadyyy/reviewly/internal/usecase/llm_provider"
	llm_providerucm "github.com/miqdadyyy/reviewly/internal/usecase/llm_provider/models"
)

type LLMProviderUsecase struct {
	providerRepository providerrp.IProviderRepository
	llmFactory         llm.ILLMFactory
}

func (u *LLMProviderUsecase) CreateLLMProvider(
	ctx context.Context,
	request llm_providerucm.CreateLLMProviderRequest,
) (response llm_providerucm.CreateLLMProviderResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	provider := &providerrpm.Provider{
		Category: constant.ProviderCategoryAI,
		Type:     request.ProviderType,
		Name:     request.Name.String,
	}

	meta := providerrpm.ProviderAIMetadata{
		AuthMode: constant.ProviderAuthModeAPIKey,
		APIKey:   request.APIKey,
		Model:    request.Model,
		BaseURL:  request.BaseURL.String,
	}

	if err := provider.SetMetadata(meta); err != nil {
		logger.Errorf("failed to set llm provider metadata: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if err := u.providerRepository.Create(ctx, provider); err != nil {
		logger.Errorf("failed to create llm provider: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	response = llm_providerucm.CreateLLMProviderResponse{
		ID:           provider.ID,
		ProviderType: string(provider.Type),
		Name:         provider.Name,
		Model:        request.Model,
	}

	return response, nil
}

func (u *LLMProviderUsecase) GetLLMProviderList(
	ctx context.Context,
) (response llm_providerucm.GetLLMProviderListResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	items, err := u.providerRepository.FindByPayload(ctx, providerrpm.FindByPayload{
		Category: null.StringFrom(string(constant.ProviderCategoryAI)),
	})
	if err != nil {
		logger.Errorf("failed to list llm providers: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	response.Items = make([]llm_providerucm.LLMProviderListItem, 0, len(items))
	for _, item := range items {
		providerItem, err := toLLMProviderItem(item)
		if err != nil {
			logger.Errorf("failed to map llm provider %d: %s", item.ID, errs.Error())
			return response, errors.New(fiber.StatusInternalServerError, err)
		}
		response.Items = append(response.Items, providerItem)
	}
	response.Total = int64(len(items))
	return response, nil
}

func (u *LLMProviderUsecase) GetLLMProviderDetail(
	ctx context.Context,
	request llm_providerucm.GetLLMProviderDetailRequest,
) (response llm_providerucm.GetLLMProviderDetailResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	provider, err := u.providerRepository.First(ctx, providerrpm.FindByPayload{
		ID:       null.IntFrom(request.ID),
		Category: null.StringFrom(string(constant.ProviderCategoryAI)),
	})
	if err != nil {
		logger.Errorf("llm provider %d not found: %s", request.ID, err.Error())
		return response, errors.New(fiber.StatusNotFound, errors.ErrConnectorNotFound)
	}

	llmProviderItem, err := toLLMProviderItem(provider)
	if err != nil {
		logger.Errorf("failed to map llm provider %d: %s", request.ID, err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	response.Provider = llmProviderItem
	return response, nil
}

func (u *LLMProviderUsecase) UpdateLLMProvider(
	ctx context.Context,
	request llm_providerucm.UpdateLLMProviderRequest,
) (response llm_providerucm.UpdateLLMProviderResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	provider, err := u.providerRepository.First(ctx, providerrpm.FindByPayload{
		ID:       null.IntFrom(request.ID),
		Category: null.StringFrom(string(constant.ProviderCategoryAI)),
	})
	if err != nil {
		logger.Errorf("llm provider %d not found: %s", request.ID, err.Error())
		return response, errors.New(fiber.StatusNotFound, errors.ErrConnectorNotFound)
	}

	meta, err := provider.AIMetadata()
	if err != nil {
		logger.Errorf("failed to read llm provider %d metadata: %s", request.ID, err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if request.Name.Valid {
		provider.Name = request.Name.String
	}
	if request.APIKey.Valid {
		meta.APIKey = request.APIKey.String
	}
	if request.Model.Valid {
		meta.Model = request.Model.String
	}
	if request.BaseURL.Valid {
		meta.BaseURL = request.BaseURL.String
	}

	if err := provider.SetMetadata(*meta); err != nil {
		logger.Errorf("failed to set llm provider %d metadata: %s", request.ID, err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if err := u.providerRepository.Update(ctx, provider); err != nil {
		logger.Errorf("failed to update llm provider %d: %s", request.ID, err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	llmProviderItem, err := toLLMProviderItem(provider)
	if err != nil {
		logger.Errorf("failed to map llm provider %d: %s", request.ID, err.Error())
		return response, errors.New(fiber.StatusInternalServerError, errors.ErrConnectorNotFound)
	}

	response.Provider = llmProviderItem
	return response, nil
}

func (u *LLMProviderUsecase) DeleteLLMProvider(
	ctx context.Context,
	request llm_providerucm.DeleteLLMProviderRequest,
) (err errors.IError) {
	logger := log.WithContext(ctx)
	if err := u.providerRepository.Delete(ctx, request.ID); err != nil {
		logger.Errorf("failed to delete llm provider %d: %s", request.ID, err.Error())
		return errors.New(fiber.StatusInternalServerError, err)
	}
	return nil
}

func (u *LLMProviderUsecase) TestLLMProvider(
	ctx context.Context,
	request llm_providerucm.TestLLMProviderRequest,
) (response llm_providerucm.TestLLMProviderResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	provider := &providerrpm.Provider{
		Category: constant.ProviderCategoryAI,
		Type:     request.ProviderType,
		Name:     string(request.ProviderType),
	}

	meta := providerrpm.ProviderAIMetadata{
		AuthMode: constant.ProviderAuthModeAPIKey,
		APIKey:   request.APIKey,
		BaseURL:  request.BaseURL.String,
	}

	if err := provider.SetMetadata(meta); err != nil {
		logger.Errorf("failed to set test llm provider metadata: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	service, err := u.llmFactory.ForProvider(provider)
	if err != nil {
		logger.Errorf("failed to build llm service for test: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	models, errs := service.ListModels(ctx)
	if errs != nil {
		logger.Errorf(
			"failed to list models for %s provider: %s",
			request.ProviderType,
			errs.Error(),
		)
		return response, errs
	}

	response.Models = models
	return response, nil
}

func NewLLMProviderUsecase(
	providerRepo providerrp.IProviderRepository,
	llmFactory llm.ILLMFactory,
) llm_provideruc.ILLMProviderUsecase {
	return &LLMProviderUsecase{
		providerRepository: providerRepo,
		llmFactory:         llmFactory,
	}
}

func toLLMProviderItem(
	provider *providerrpm.Provider,
) (llmProvider llm_providerucm.LLMProviderListItem, err error) {
	meta, err := provider.AIMetadata()
	if err != nil {
		return llmProvider, errors.New(fiber.StatusInternalServerError, err)
	}

	llmProvider = mask.Apply[llm_providerucm.LLMProviderListItem](
		llm_providerucm.LLMProviderListItem{
			ID:           provider.ID,
			ProviderType: string(provider.Type),
			Name:         provider.Name,
			Model:        meta.Model,
			BaseURL:      meta.BaseURL,
			APIKey:       meta.APIKey,
			CreatedAt:    provider.CreatedAt,
			UpdatedAt:    provider.UpdatedAt,
		},
	)
	return llmProvider, nil
}
