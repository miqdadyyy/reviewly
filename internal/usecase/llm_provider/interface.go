package llm_provider

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	llm_providerucm "github.com/miqdadyyy/reviewly/internal/usecase/llm_provider/models"
)

type ILLMProviderUsecase interface {
	CreateLLMProvider(
		ctx context.Context,
		request llm_providerucm.CreateLLMProviderRequest,
	) (response llm_providerucm.CreateLLMProviderResponse, errs errors.IError)
	GetLLMProviderList(
		ctx context.Context,
	) (response llm_providerucm.GetLLMProviderListResponse, errs errors.IError)
	GetLLMProviderDetail(
		ctx context.Context,
		request llm_providerucm.GetLLMProviderDetailRequest,
	) (response llm_providerucm.GetLLMProviderDetailResponse, errs errors.IError)
	UpdateLLMProvider(
		ctx context.Context,
		request llm_providerucm.UpdateLLMProviderRequest,
	) (response llm_providerucm.UpdateLLMProviderResponse, errs errors.IError)
	DeleteLLMProvider(
		ctx context.Context,
		request llm_providerucm.DeleteLLMProviderRequest,
	) (err errors.IError)
	TestLLMProvider(
		ctx context.Context,
		request llm_providerucm.TestLLMProviderRequest,
	) (response llm_providerucm.TestLLMProviderResponse, errs errors.IError)
}
