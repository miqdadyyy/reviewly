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
	llm_connectoruc "github.com/miqdadyyy/reviewly/internal/usecase/llm_provider"
	llm_connectorucm "github.com/miqdadyyy/reviewly/internal/usecase/llm_provider/models"
)

type LLMConnectorUsecase struct {
	providerRepository providerrp.IProviderRepository
	llmFactory         llm.ILLMFactory
}

func (u *LLMConnectorUsecase) CreateLLMProvider(
	ctx context.Context,
	request llm_connectorucm.CreateLLMProviderRequest,
) (response llm_connectorucm.CreateLLMProviderResponse, errs errors.IError) {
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
		logger.Errorf("failed to set ai connector metadata: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if err := u.providerRepository.Create(ctx, provider); err != nil {
		logger.Errorf("failed to create ai connector: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	response = llm_connectorucm.CreateLLMProviderResponse{
		ID:           provider.ID,
		ProviderType: string(provider.Type),
		Name:         provider.Name,
		Model:        request.Model,
	}

	return response, nil
}

func (u *LLMConnectorUsecase) GetLLMProviderList(
	ctx context.Context,
) (response llm_connectorucm.GetLLMProviderListResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	items, err := u.providerRepository.FindByPayload(ctx, providerrpm.FindByPayload{
		Category: null.StringFrom(string(constant.ProviderCategoryAI)),
	})
	if err != nil {
		logger.Errorf("failed to list ai connectors: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	response.Items = make([]llm_connectorucm.LLMProviderListItem, 0, len(items))
	for _, item := range items {
		connectorItem, err := toConnectorResponse(item)
		if err != nil {
			logger.Errorf("failed to map ai connector %d: %s", item.ID, errs.Error())
			return response, errors.New(fiber.StatusInternalServerError, err)
		}
		response.Items = append(response.Items, connectorItem)
	}
	response.Total = int64(len(items))
	return response, nil
}

func (u *LLMConnectorUsecase) GetLLMProviderDetail(
	ctx context.Context,
	request llm_connectorucm.GetLLMProviderDetailRequest,
) (response llm_connectorucm.GetLLMProviderDetailResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	provider, err := u.providerRepository.First(ctx, providerrpm.FindByPayload{
		ID:       null.IntFrom(request.ID),
		Category: null.StringFrom(string(constant.ProviderCategoryAI)),
	})
	if err != nil {
		logger.Errorf("ai connector %d not found: %s", request.ID, err.Error())
		return response, errors.New(fiber.StatusNotFound, errors.ErrConnectorNotFound)
	}

	connectorItem, err := toConnectorResponse(provider)
	if err != nil {
		logger.Errorf("failed to map ai connector %d: %s", request.ID, err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	response.Provider = connectorItem
	return response, nil
}

func (u *LLMConnectorUsecase) UpdateLLMProvider(
	ctx context.Context,
	request llm_connectorucm.UpdateLLMProviderRequest,
) (response llm_connectorucm.UpdateLLMProviderResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	provider, err := u.providerRepository.First(ctx, providerrpm.FindByPayload{
		ID:       null.IntFrom(request.ID),
		Category: null.StringFrom(string(constant.ProviderCategoryAI)),
	})
	if err != nil {
		logger.Errorf("ai connector %d not found: %s", request.ID, err.Error())
		return response, errors.New(fiber.StatusNotFound, errors.ErrConnectorNotFound)
	}

	meta, err := provider.AIMetadata()
	if err != nil {
		logger.Errorf("failed to read ai connector %d metadata: %s", request.ID, err.Error())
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
		logger.Errorf("failed to set ai connector %d metadata: %s", request.ID, err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if err := u.providerRepository.Update(ctx, provider); err != nil {
		logger.Errorf("failed to update ai connector %d: %s", request.ID, err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	connectorItem, err := toConnectorResponse(provider)
	if err != nil {
		logger.Errorf("failed to map ai connector %d: %s", request.ID, err.Error())
		return response, errors.New(fiber.StatusInternalServerError, errors.ErrConnectorNotFound)
	}

	response.Provider = connectorItem
	return response, nil
}

func (u *LLMConnectorUsecase) DeleteLLMProvider(
	ctx context.Context,
	request llm_connectorucm.DeleteLLMProviderRequest,
) (err errors.IError) {
	logger := log.WithContext(ctx)
	if err := u.providerRepository.Delete(ctx, request.ID); err != nil {
		logger.Errorf("failed to delete ai connector %d: %s", request.ID, err.Error())
		return errors.New(fiber.StatusInternalServerError, err)
	}
	return nil
}

func (u *LLMConnectorUsecase) TestLLMProvider(
	ctx context.Context,
	request llm_connectorucm.TestLLMProviderRequest,
) (response llm_connectorucm.TestLLMProviderResponse, errs errors.IError) {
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
		logger.Errorf("failed to set test ai connector metadata: %s", err.Error())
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
			"failed to list models for %s connector: %s",
			request.ProviderType,
			errs.Error(),
		)
		return response, errs
	}

	response.Models = models
	return response, nil
}

func NewAIConnectorUsecase(
	providerRepo providerrp.IProviderRepository,
	llmFactory llm.ILLMFactory,
) llm_connectoruc.ILLMProviderUsecase {
	return &LLMConnectorUsecase{
		providerRepository: providerRepo,
		llmFactory:         llmFactory,
	}
}

func toConnectorResponse(
	provider *providerrpm.Provider,
) (connector llm_connectorucm.LLMProviderListItem, err error) {
	meta, err := provider.AIMetadata()
	if err != nil {
		return connector, errors.New(fiber.StatusInternalServerError, err)
	}

	connector = mask.Apply[llm_connectorucm.LLMProviderListItem](
		llm_connectorucm.LLMProviderListItem{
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
	return connector, nil
}
