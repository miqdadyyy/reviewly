package aiconnector

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	aiconnectorucm "github.com/miqdadyyy/reviewly/internal/usecase/aiconnector/models"
)

type IAIConnectorUsecase interface {
	Create(ctx context.Context, req aiconnectorucm.CreateConnectorRequest) (resp *aiconnectorucm.CreateConnectorResponse, err errors.IError)
	List(ctx context.Context) (items []*aiconnectorucm.ConnectorResponse, err errors.IError)
	Get(ctx context.Context, id int64) (resp *aiconnectorucm.ConnectorResponse, err errors.IError)
	Update(ctx context.Context, id int64, req aiconnectorucm.UpdateConnectorRequest) (resp *aiconnectorucm.ConnectorResponse, err errors.IError)
	Delete(ctx context.Context, id int64) (err errors.IError)
	Test(ctx context.Context, req aiconnectorucm.TestConnectorRequest) (resp *aiconnectorucm.TestConnectorResponse, err errors.IError)
}
