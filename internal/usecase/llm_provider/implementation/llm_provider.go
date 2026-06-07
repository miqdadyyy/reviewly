package implementation

import (
	"context"
	stderrors "errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"gopkg.in/guregu/null.v4"
	"gorm.io/gorm"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/mask"
	providerrp "github.com/miqdadyyy/reviewly/internal/repository/provider"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	settingrp "github.com/miqdadyyy/reviewly/internal/repository/setting"
	settingrpm "github.com/miqdadyyy/reviewly/internal/repository/setting/models"
	llm "github.com/miqdadyyy/reviewly/internal/services/llm"
	llm_provideruc "github.com/miqdadyyy/reviewly/internal/usecase/llm_provider"
	llm_providerucm "github.com/miqdadyyy/reviewly/internal/usecase/llm_provider/models"
)

type LLMProviderUsecase struct {
	providerRepository providerrp.IProviderRepository
	settingRepository  settingrp.ISettingRepository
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

	existingCount, err := u.providerRepository.CountByPayload(ctx, providerrpm.FindByPayload{
		Category: null.StringFrom(string(constant.ProviderCategoryAI)),
	})
	if err != nil {
		logger.Errorf("failed to count llm providers: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if err := u.providerRepository.Create(ctx, provider); err != nil {
		logger.Errorf("failed to create llm provider: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	// The first LLM provider is automatically promoted to the default connector
	// so the system has a usable default without any configuration.
	if request.IsDefault.ValueOrZero() || existingCount == 0 {
		if errs := u.setDefaultConnector(ctx, provider.ID); errs != nil {
			return response, errs
		}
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

	defaultConnectorID, errs := u.getDefaultConnectorID(ctx)
	if errs != nil {
		return response, errs
	}

	response.Items = make([]llm_providerucm.LLMProviderListItem, 0, len(items))
	for _, item := range items {
		providerItem, err := toLLMProviderItem(item)
		if err != nil {
			logger.Errorf("failed to map llm provider %d: %s", item.ID, err.Error())
			return response, errors.New(fiber.StatusInternalServerError, err)
		}
		providerItem.IsDefault = defaultConnectorID.Valid &&
			defaultConnectorID.Int64 == item.ID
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

	defaultConnectorID, errs := u.getDefaultConnectorID(ctx)
	if errs != nil {
		return response, errs
	}
	llmProviderItem.IsDefault = defaultConnectorID.Valid &&
		defaultConnectorID.Int64 == provider.ID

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

	if request.IsDefault.Valid {
		if request.IsDefault.Bool {
			if errs := u.setDefaultConnector(ctx, provider.ID); errs != nil {
				return response, errs
			}
		} else if errs := u.clearDefaultConnectorIfMatches(ctx, provider.ID); errs != nil {
			return response, errs
		}
	}

	llmProviderItem, err := toLLMProviderItem(provider)
	if err != nil {
		logger.Errorf("failed to map llm provider %d: %s", request.ID, err.Error())
		return response, errors.New(fiber.StatusInternalServerError, errors.ErrConnectorNotFound)
	}

	defaultConnectorID, errs := u.getDefaultConnectorID(ctx)
	if errs != nil {
		return response, errs
	}
	llmProviderItem.IsDefault = defaultConnectorID.Valid &&
		defaultConnectorID.Int64 == provider.ID

	response.Provider = llmProviderItem
	return response, nil
}

func (u *LLMProviderUsecase) DeleteLLMProvider(
	ctx context.Context,
	request llm_providerucm.DeleteLLMProviderRequest,
) (err errors.IError) {
	logger := log.WithContext(ctx)
	if errs := u.clearDefaultConnectorIfMatches(ctx, request.ID); errs != nil {
		return errs
	}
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
	settingRepo settingrp.ISettingRepository,
	llmFactory llm.ILLMFactory,
) llm_provideruc.ILLMProviderUsecase {
	return &LLMProviderUsecase{
		providerRepository: providerRepo,
		settingRepository:  settingRepo,
		llmFactory:         llmFactory,
	}
}

func (u *LLMProviderUsecase) getDefaultConnectorID(
	ctx context.Context,
) (null.Int, errors.IError) {
	logger := log.WithContext(ctx)
	setting, err := u.settingRepository.First(ctx, settingrpm.FindByPayload{
		Type: null.StringFrom(string(constant.SettingTypeLLM)),
		Key:  null.StringFrom(constant.SettingKeyLLMDefaultConnector),
	})
	if err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return null.Int{}, nil
		}
		logger.Errorf("failed to load default ai connector setting: %s", err.Error())
		return null.Int{}, errors.New(fiber.StatusInternalServerError, err)
	}

	id, parseErr := strconv.ParseInt(setting.Value, 10, 64)
	if parseErr != nil || id <= 0 {
		return null.Int{}, nil
	}
	return null.IntFrom(id), nil
}

func (u *LLMProviderUsecase) setDefaultConnector(
	ctx context.Context,
	connectorID int64,
) errors.IError {
	logger := log.WithContext(ctx)
	setting := &settingrpm.Setting{
		Type:     constant.SettingTypeLLM,
		Key:      constant.SettingKeyLLMDefaultConnector,
		Value:    strconv.FormatInt(connectorID, 10),
		Metadata: []byte("{}"),
	}
	if err := u.settingRepository.Upsert(ctx, setting); err != nil {
		logger.Errorf("failed to set default ai connector %d: %s", connectorID, err.Error())
		return errors.New(fiber.StatusInternalServerError, err)
	}
	return nil
}

func (u *LLMProviderUsecase) clearDefaultConnectorIfMatches(
	ctx context.Context,
	connectorID int64,
) errors.IError {
	logger := log.WithContext(ctx)
	current, errs := u.getDefaultConnectorID(ctx)
	if errs != nil {
		return errs
	}
	if !current.Valid || current.Int64 != connectorID {
		return nil
	}

	setting := &settingrpm.Setting{
		Type:     constant.SettingTypeLLM,
		Key:      constant.SettingKeyLLMDefaultConnector,
		Value:    "",
		Metadata: []byte("{}"),
	}
	if err := u.settingRepository.Upsert(ctx, setting); err != nil {
		logger.Errorf("failed to clear default ai connector %d: %s", connectorID, err.Error())
		return errors.New(fiber.StatusInternalServerError, err)
	}
	return nil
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
