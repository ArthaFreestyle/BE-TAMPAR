package service

import (
	"context"

	"ArthaFreestyle/Init/internal/model"
	"ArthaFreestyle/Init/internal/repository"
)

type UserService struct {
	userRepo       *repository.UserRepository
	investmentRepo *repository.InvestmentRepository
}

func NewUserService(userRepo *repository.UserRepository, investmentRepo *repository.InvestmentRepository) *UserService {
	return &UserService{userRepo: userRepo, investmentRepo: investmentRepo}
}

type UserProfileResponse struct {
	User              *model.User              `json:"user"`
	SUA               float64                  `json:"sua"`
	InvestmentTargets []model.InvestmentTarget `json:"investment_targets"`
}

func (s *UserService) UpsertProfile(ctx context.Context, userID string, req *model.UserProfileRequest) (*UserProfileResponse, error) {
	user, err := s.userRepo.Upsert(ctx, userID, req)
	if err != nil {
		return nil, err
	}

	var targets []model.InvestmentTarget
	if len(req.InvestmentTargets) > 0 {
		targets, err = s.investmentRepo.ReplaceAll(ctx, userID, req.InvestmentTargets)
		if err != nil {
			return nil, err
		}
	}
	if targets == nil {
		targets = []model.InvestmentTarget{}
	}

	sua := user.MonthlyIncome - (user.MonthlyNeeds + user.MonthlyDebt)

	return &UserProfileResponse{
		User:              user,
		SUA:               sua,
		InvestmentTargets: targets,
	}, nil
}

func (s *UserService) GetProfile(ctx context.Context, userID string) (*UserProfileResponse, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	targets, err := s.investmentRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if targets == nil {
		targets = []model.InvestmentTarget{}
	}

	sua := user.MonthlyIncome - (user.MonthlyNeeds + user.MonthlyDebt)

	return &UserProfileResponse{
		User:              user,
		SUA:               sua,
		InvestmentTargets: targets,
	}, nil
}

func (s *UserService) CalculateSUA(user *model.User) float64 {
	return user.MonthlyIncome - (user.MonthlyNeeds + user.MonthlyDebt)
}
