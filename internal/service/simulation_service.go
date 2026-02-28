package service

import "math"

type SimulationService struct{}

func NewSimulationService() *SimulationService {
	return &SimulationService{}
}

// CalculateFV computes Future Value using compound interest: FV = PV * (1 + r)^n
func (s *SimulationService) CalculateFV(principal, annualReturn float64, years int) float64 {
	return math.Round(principal*math.Pow(1+annualReturn, float64(years))*100) / 100
}
