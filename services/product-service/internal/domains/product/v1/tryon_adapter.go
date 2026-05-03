package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/product-service/internal/clients/tryon"
)

type tryOnAdapter struct {
	client *tryon.Client
}

func NewTryOnAdapter(client *tryon.Client) TryOnClient {
	return &tryOnAdapter{client: client}
}

func (a *tryOnAdapter) TryOn(ctx context.Context, req *TryOnRequest) (*TryOnResponse, error) {
	tryonReq := &tryon.TryOnRequest{
		PersonImageUrl:    req.PersonImageUrl,
		ClothImageUrl:     req.ClothImageUrl,
		ClothType:         req.ClothType,
		NumInferenceSteps: req.NumInferenceSteps,
	}

	tryonResp, err := a.client.TryOn(ctx, tryonReq)
	if err != nil {
		return nil, err
	}

	return &TryOnResponse{
		PersonImageUrl:  tryonResp.PersonImageUrl,
		ClothImageUrl:   tryonResp.ClothImageUrl,
		ResultImagePath: tryonResp.ResultImagePath,
		ProcessingTime:  tryonResp.ProcessingTime,
	}, nil
}
