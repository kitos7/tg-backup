package telegram

import (
	"context"

	"github.com/kitos7/tg-backup/internal/config"
)

type ClientFactory struct {
	apiHash string
	apiID   int
	dataDir string
}

func NewClientFactory(cfg *config.Config) *ClientFactory {
	return &ClientFactory{apiHash: cfg.APIHash, apiID: cfg.APIID, dataDir: cfg.DataDir}
}

func (f *ClientFactory) NewClient(ctx context.Context, phone string) (*Client, error) {
	return NewClient(
		ctx,
		NewClientInput{
			APIHash: f.apiHash,
			APIID:   f.apiID,
			Phone:   phone,
			DataDir: f.dataDir,
		},
	)
}
