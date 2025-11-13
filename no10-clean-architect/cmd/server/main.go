package main

import (
	"no10-clean-architect/internal/handler"
	"no10-clean-architect/internal/repository"
	"no10-clean-architect/internal/usecase"
	"no10-clean-architect/pkg"
)

func main() {
	
	// Create server
	server := pkg.NewServer("8080")

	// Dependencies
	repo := repository.NewReportRepository()
	uc := usecase.NewReportUsecase(repo)
	h := handler.NewReportHandler(uc)


	// Routes
	server.Engine.GET("/reports/negative-balances", h.GetNegativeBalanceReport)

	// Start server
	server.Start()
}
