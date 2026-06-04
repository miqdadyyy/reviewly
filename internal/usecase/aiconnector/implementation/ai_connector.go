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
	aiconnectoruc "github.com/miqdadyyy/reviewly/internal/usecase/aiconnector"
	aiconnectorucm "github.com/miqdadyyy/reviewly/internal/usecase/aiconnector/models"
)

type AIConnectorUsecase struct {
	providerRepo providerrp.IProviderRepository
	llmFactory   llm.ILLMFactory
}

func NewAIConnectorUsecase(
	providerRepo providerrp.IProviderRepository,
	llmFactory llm.ILLMFactory,
) aiconnectoruc.IAIConnectorUsecase {
	return &AIConnectorUsecase{
		providerRepo: providerRepo,
		llmFactory:   llmFactory,
	}
}

func (u *AIConnectorUsecase) Create(
	ctx context.Context,
	req aiconnectorucm.CreateConnectorRequest,
) (*aiconnectorucm.CreateConnectorResponse, errors.IError) {
	logger := log.WithContext(ctx)

	name := req.Name.String
	if !req.Name.Valid || name == "" {
		name = string(req.ProviderType)
	}

	provider := &providerrpm.Provider{
		Category: constant.ProviderCategoryAI,
		Type:     req.ProviderType,
		Name:     name,
	}

	meta := providerrpm.ProviderAIMetadata{
		AuthMode: constant.ProviderAuthModeAPIKey,
		APIKey:   req.APIKey,
		Model:    req.Model,
		BaseURL:  req.BaseURL.String,
	}

	if err := provider.SetMetadata(meta); err != nil {
		logger.Errorf("failed to set ai connector metadata: %s", err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	if err := u.providerRepo.Create(ctx, provider); err != nil {
		logger.Errorf("failed to create ai connector: %s", err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	return &aiconnectorucm.CreateConnectorResponse{
		ID:           provider.ID,
		ProviderType: string(provider.Type),
		Name:         provider.Name,
		Model:        req.Model,
	}, nil
}

func (u *AIConnectorUsecase) List(
	ctx context.Context,
) ([]*aiconnectorucm.ConnectorResponse, errors.IError) {
	logger := log.WithContext(ctx)
	items, err := u.providerRepo.FindByPayload(ctx, providerrpm.FindByPayload{
		Category: null.StringFrom(string(constant.ProviderCategoryAI)),
	})
	if err != nil {
		logger.Errorf("failed to list ai connectors: %s", err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	out := make([]*aiconnectorucm.ConnectorResponse, 0, len(items))
	for _, item := range items {
		resp, errs := toConnectorResponse(item)
		if errs != nil {
			logger.Errorf("failed to map ai connector %d: %s", item.ID, errs.Error())
			return nil, errs
		}
		out = append(out, resp)
	}
	return out, nil
}

func (u *AIConnectorUsecase) Get(
	ctx context.Context,
	id int64,
) (*aiconnectorucm.ConnectorResponse, errors.IError) {
	provider, errs := u.loadConnector(ctx, id)
	if errs != nil {
		return nil, errs
	}
	return toConnectorResponse(provider)
}

func (u *AIConnectorUsecase) Update(
	ctx context.Context,
	id int64,
	req aiconnectorucm.UpdateConnectorRequest,
) (*aiconnectorucm.ConnectorResponse, errors.IError) {
	logger := log.WithContext(ctx)
	provider, errs := u.loadConnector(ctx, id)
	if errs != nil {
		return nil, errs
	}

	meta, err := provider.AIMetadata()
	if err != nil {
		logger.Errorf("failed to read ai connector %d metadata: %s", id, err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	if req.Name.Valid {
		provider.Name = req.Name.String
	}
	if req.APIKey.Valid {
		meta.APIKey = req.APIKey.String
	}
	if req.Model.Valid {
		meta.Model = req.Model.String
	}
	if req.BaseURL.Valid {
		meta.BaseURL = req.BaseURL.String
	}

	if err := provider.SetMetadata(*meta); err != nil {
		logger.Errorf("failed to set ai connector %d metadata: %s", id, err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	if err := u.providerRepo.Update(ctx, provider); err != nil {
		logger.Errorf("failed to update ai connector %d: %s", id, err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	return toConnectorResponse(provider)
}

func (u *AIConnectorUsecase) Delete(ctx context.Context, id int64) errors.IError {
	logger := log.WithContext(ctx)
	if _, errs := u.loadConnector(ctx, id); errs != nil {
		return errs
	}

	if err := u.providerRepo.Delete(ctx, id); err != nil {
		logger.Errorf("failed to delete ai connector %d: %s", id, err.Error())
		return errors.New(fiber.StatusInternalServerError, err)
	}
	return nil
}

func (u *AIConnectorUsecase) Test(
	ctx context.Context,
	req aiconnectorucm.TestConnectorRequest,
) (*aiconnectorucm.TestConnectorResponse, errors.IError) {
	logger := log.WithContext(ctx)

	provider := &providerrpm.Provider{
		Category: constant.ProviderCategoryAI,
		Type:     req.ProviderType,
		Name:     string(req.ProviderType),
	}

	meta := providerrpm.ProviderAIMetadata{
		AuthMode: constant.ProviderAuthModeAPIKey,
		APIKey:   req.APIKey,
		BaseURL:  req.BaseURL.String,
	}

	if err := provider.SetMetadata(meta); err != nil {
		logger.Errorf("failed to set test ai connector metadata: %s", err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	service, errs := u.llmFactory.ForProvider(provider)
	if errs != nil {
		logger.Errorf("failed to build llm service for test: %s", errs.Error())
		return nil, errs
	}

	models, errs := service.ListModels(ctx)
	if errs != nil {
		logger.Errorf("failed to list models for %s connector: %s", req.ProviderType, errs.Error())
		return nil, errs
	}

	return &aiconnectorucm.TestConnectorResponse{
		Models: models,
	}, nil
}

func (u *AIConnectorUsecase) loadConnector(
	ctx context.Context,
	id int64,
) (*providerrpm.Provider, errors.IError) {
	logger := log.WithContext(ctx)
	provider, err := u.providerRepo.First(ctx, providerrpm.FindByPayload{
		ID:       null.IntFrom(id),
		Category: null.StringFrom(string(constant.ProviderCategoryAI)),
	})
	if err != nil {
		logger.Errorf("ai connector %d not found: %s", id, err.Error())
		return nil, errors.New(fiber.StatusNotFound, errors.ErrConnectorNotFound)
	}
	return provider, nil
}

func toConnectorResponse(
	provider *providerrpm.Provider,
) (*aiconnectorucm.ConnectorResponse, errors.IError) {
	meta, err := provider.AIMetadata()
	if err != nil {
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	resp := mask.Apply(aiconnectorucm.ConnectorResponse{
		ID:           provider.ID,
		ProviderType: string(provider.Type),
		Name:         provider.Name,
		Model:        meta.Model,
		BaseURL:      meta.BaseURL,
		APIKey:       meta.APIKey,
		CreatedAt:    provider.CreatedAt,
		UpdatedAt:    provider.UpdatedAt,
	})
	return &resp, nil
}
