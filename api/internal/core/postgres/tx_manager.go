package postgres

import (
	"context"

	trmpgx "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
	"github.com/avito-tech/go-transaction-manager/trm/v2"
	"github.com/avito-tech/go-transaction-manager/trm/v2/manager"
)

type CtxGetter interface {
	DefaultTrOrDB(ctx context.Context, db trmpgx.Tr) trmpgx.Tr
	TrOrDB(ctx context.Context, key trm.CtxKey, db trmpgx.Tr) trmpgx.Tr
}

func provideTxManager(client DBTX) trm.Manager {
	return manager.Must(trmpgx.NewDefaultFactory(client))
}
