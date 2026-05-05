package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/loyalty/v1/dto"
	"github.com/Baocq711/be-dacn/auth-service/internal/domains/loyalty/v1/enum"
	grpcError "github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
)

type ServiceDeps struct {
	Repository Repository

	Grpc *grpcError.Error
}

type Service interface {
	GetPointsBalance(context.Context, *dto.GetPointsBalanceInput, metadata.RequestMetadata) (*dto.GetPointsBalanceResponse, error)
	GetPointHistory(context.Context, *dto.GetPointHistoryInput, metadata.RequestMetadata) (*dto.GetPointHistoryResponse, error)
	EarnPoints(context.Context, *dto.EarnPointsInput, metadata.RequestMetadata) (*dto.EarnPointsResponse, error)
	RedeemPoints(context.Context, *dto.RedeemPointsInput, metadata.RequestMetadata) (*dto.RedeemPointsResponse, error)
	RefundPoints(context.Context, *dto.RefundPointsInput, metadata.RequestMetadata) (*dto.RefundPointsResponse, error)
	AdjustPoints(context.Context, *dto.AdjustPointsInput, metadata.RequestMetadata) (*dto.AdjustPointsResponse, error)
}

type service struct {
	repository Repository
	grpc       *grpcError.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		repository: deps.Repository,
		grpc:       deps.Grpc,
	}
}

func (s *service) GetPointsBalance(ctx context.Context, input *dto.GetPointsBalanceInput, md metadata.RequestMetadata) (*dto.GetPointsBalanceResponse, error) {
	points, err := s.repository.GetUserLoyaltyPoints(ctx, &dto.GetUserLoyaltyPointsParams{
		UserId: input.UserId,
	})
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, s.grpc.NotFound("Không tìm thấy người dùng")
		}
		return nil, s.grpc.WithLoggerMessage("Lỗi khi lấy điểm loyalty").WithErr(err).Internal()
	}

	return &dto.GetPointsBalanceResponse{
		Points: points,
	}, nil
}

func (s *service) GetPointHistory(ctx context.Context, input *dto.GetPointHistoryInput, md metadata.RequestMetadata) (*dto.GetPointHistoryResponse, error) {
	if input.Page == nil {
		input.Page = new(int64)
		*input.Page = 1
	}
	if input.PerPage == nil {
		input.PerPage = new(int64)
		*input.PerPage = 10
	}

	page := max(1, *input.Page)
	limit := max(1, *input.PerPage)
	offset := (page - 1) * limit

	type listResult struct {
		items []*dto.ListPointTransactionsResult
		err   error
	}
	type countResult struct {
		count int64
		err   error
	}

	listCh := make(chan listResult, 1)
	countCh := make(chan countResult, 1)

	go func() {
		items, err := s.repository.ListPointTransactions(ctx, &dto.ListPointTransactionsParams{
			UserId: input.UserId,
			Limit:  int32(limit),
			Offset: int32(offset),
		})
		listCh <- listResult{items: items, err: err}
	}()

	go func() {
		count, err := s.repository.CountPointTransactions(ctx, &dto.CountPointTransactionsParams{
			UserId: input.UserId,
		})
		countCh <- countResult{count: count, err: err}
	}()

	lResult := <-listCh
	if lResult.err != nil {
		return nil, s.grpc.WithLoggerMessage("Lỗi khi lấy lịch sử giao dịch điểm").WithErr(lResult.err).Internal()
	}

	cResult := <-countCh
	if cResult.err != nil {
		return nil, s.grpc.WithLoggerMessage("Lỗi khi đếm giao dịch điểm").WithErr(cResult.err).Internal()
	}

	transactions := make([]*dto.PointTransaction, len(lResult.items))
	for i, item := range lResult.items {
		transactions[i] = &dto.PointTransaction{
			PointTransactionId: item.PointTransactionId,
			UserId:             item.UserId,
			Type:               item.Type,
			Points:             item.Points,
			BalanceAfter:       item.BalanceAfter,
			ReferenceType:      item.ReferenceType,
			ReferenceId:        item.ReferenceId,
			Description:        item.Description,
			CreatedAt:          item.CreatedAt,
		}
	}

	return &dto.GetPointHistoryResponse{
		Transactions: transactions,
		TotalItems:   cResult.count,
		CurrentPage:  page,
		PageSize:     limit,
		TotalPages:   (cResult.count + limit - 1) / limit,
	}, nil
}

func (s *service) EarnPoints(ctx context.Context, input *dto.EarnPointsInput, md metadata.RequestMetadata) (*dto.EarnPointsResponse, error) {
	if input.Points <= 0 {
		return nil, s.grpc.InvalidArgument("Số điểm phải lớn hơn 0")
	}

	balanceAfter, err := s.repository.UpdateUserLoyaltyPoints(ctx, &dto.UpdateUserLoyaltyPointsParams{
		UserId: input.UserId,
		Points: input.Points,
	})
	if err != nil {
		if errors.Is(err, ErrInsufficientPoints) {
			return nil, s.grpc.NotFound("Không tìm thấy người dùng")
		}
		return nil, s.grpc.WithLoggerMessage("Lỗi khi cộng điểm loyalty").WithErr(err).Internal()
	}

	_, err = s.repository.CreatePointTransaction(ctx, &dto.CreatePointTransactionParams{
		UserId:        input.UserId,
		Type:          enum.PointTransactionType_EARN,
		Points:        input.Points,
		BalanceAfter:  balanceAfter,
		ReferenceType: input.ReferenceType,
		ReferenceId:   input.ReferenceId,
		Description:   input.Description,
	})
	if err != nil {
		return nil, s.grpc.WithLoggerMessage("Lỗi khi tạo giao dịch điểm").WithErr(err).Internal()
	}

	return &dto.EarnPointsResponse{
		BalanceAfter: balanceAfter,
	}, nil
}

func (s *service) RedeemPoints(ctx context.Context, input *dto.RedeemPointsInput, md metadata.RequestMetadata) (*dto.RedeemPointsResponse, error) {
	if input.Points <= 0 {
		return nil, s.grpc.InvalidArgument("Số điểm phải lớn hơn 0")
	}

	balanceAfter, err := s.repository.UpdateUserLoyaltyPoints(ctx, &dto.UpdateUserLoyaltyPointsParams{
		UserId: input.UserId,
		Points: -input.Points,
	})
	if err != nil {
		if errors.Is(err, ErrInsufficientPoints) {
			return nil, s.grpc.InvalidArgument("Không đủ điểm loyalty")
		}
		return nil, s.grpc.WithLoggerMessage("Lỗi khi trừ điểm loyalty").WithErr(err).Internal()
	}

	_, err = s.repository.CreatePointTransaction(ctx, &dto.CreatePointTransactionParams{
		UserId:        input.UserId,
		Type:          enum.PointTransactionType_REDEEM,
		Points:        -input.Points,
		BalanceAfter:  balanceAfter,
		ReferenceType: input.ReferenceType,
		ReferenceId:   input.ReferenceId,
		Description:   input.Description,
	})
	if err != nil {
		return nil, s.grpc.WithLoggerMessage("Lỗi khi tạo giao dịch điểm").WithErr(err).Internal()
	}

	return &dto.RedeemPointsResponse{
		BalanceAfter: balanceAfter,
	}, nil
}

func (s *service) RefundPoints(ctx context.Context, input *dto.RefundPointsInput, md metadata.RequestMetadata) (*dto.RefundPointsResponse, error) {
	refType := input.ReferenceType
	originalTx, err := s.repository.GetPointTransactionByReference(ctx, &dto.GetPointTransactionByReferenceParams{
		ReferenceType: &refType,
		ReferenceId:   &input.ReferenceId,
		Type:          enum.PointTransactionType_REDEEM,
	})
	if err != nil {
		if errors.Is(err, ErrPointTransactionNotFound) {
			return nil, s.grpc.NotFound("Không tìm thấy giao dịch điểm gốc")
		}
		return nil, s.grpc.WithLoggerMessage("Lỗi khi tìm giao dịch điểm gốc").WithErr(err).Internal()
	}

	refundPoints := -originalTx.Points // originalTx.Points is negative for REDEEM

	balanceAfter, err := s.repository.UpdateUserLoyaltyPoints(ctx, &dto.UpdateUserLoyaltyPointsParams{
		UserId: input.UserId,
		Points: refundPoints,
	})
	if err != nil {
		return nil, s.grpc.WithLoggerMessage("Lỗi khi hoàn điểm loyalty").WithErr(err).Internal()
	}

	refTypeStr := "refund"
	desc := "Hoàn điểm từ giao dịch gốc"
	_, err = s.repository.CreatePointTransaction(ctx, &dto.CreatePointTransactionParams{
		UserId:        input.UserId,
		Type:          enum.PointTransactionType_EARN,
		Points:        refundPoints,
		BalanceAfter:  balanceAfter,
		ReferenceType: &refTypeStr,
		ReferenceId:   &input.ReferenceId,
		Description:   &desc,
	})
	if err != nil {
		return nil, s.grpc.WithLoggerMessage("Lỗi khi tạo giao dịch hoàn điểm").WithErr(err).Internal()
	}

	return &dto.RefundPointsResponse{
		BalanceAfter: balanceAfter,
	}, nil
}

func (s *service) AdjustPoints(ctx context.Context, input *dto.AdjustPointsInput, md metadata.RequestMetadata) (*dto.AdjustPointsResponse, error) {
	balanceAfter, err := s.repository.UpdateUserLoyaltyPoints(ctx, &dto.UpdateUserLoyaltyPointsParams{
		UserId: input.UserId,
		Points: input.Points,
	})
	if err != nil {
		if errors.Is(err, ErrInsufficientPoints) {
			return nil, s.grpc.InvalidArgument("Không đủ điểm loyalty để điều chỉnh")
		}
		return nil, s.grpc.WithLoggerMessage("Lỗi khi điều chỉnh điểm loyalty").WithErr(err).Internal()
	}

	_, err = s.repository.CreatePointTransaction(ctx, &dto.CreatePointTransactionParams{
		UserId:       input.UserId,
		Type:         enum.PointTransactionType_ADJUST,
		Points:       input.Points,
		BalanceAfter: balanceAfter,
		Description:  input.Description,
	})
	if err != nil {
		return nil, s.grpc.WithLoggerMessage("Lỗi khi tạo giao dịch điều chỉnh điểm").WithErr(err).Internal()
	}

	return &dto.AdjustPointsResponse{
		BalanceAfter: balanceAfter,
	}, nil
}
