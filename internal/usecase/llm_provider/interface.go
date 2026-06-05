package llm_connector

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	aiconnectorucm "github.com/miqdadyyy/reviewly/internal/usecase/llm_connector/models"
)

type ILLMConnectorUsecase interface {
	CreateConnector(
		ctx context.Context,
		request aiconnectorucm.CreateConnectorRequest,
	) (response aiconnectorucm.CreateConnectorResponse, errs errors.IError)
	GetConnectorList(
		ctx context.Context,
	) (response aiconnectorucm.GetConnectorListResponse, errs errors.IError)
	GetConnectorDetail(
		ctx context.Context,
		request aiconnectorucm.GetConnectorDetailRequest,
	) (response aiconnectorucm.GetConnectorDetailResponse, errs errors.IError)
	UpdateConnector(
		ctx context.Context,
		request aiconnectorucm.UpdateConnectorRequest,
	) (response aiconnectorucm.UpdateConnectorResponse, errs errors.IError)
	DeleteConnector(
		ctx context.Context,
		request aiconnectorucm.DeleteConnectorRequest,
	) (err errors.IError)
	TestConnector(
		ctx context.Context,
		request aiconnectorucm.TestConnectorRequest,
	) (response aiconnectorucm.TestConnectorResponse, errs errors.IError)
}
