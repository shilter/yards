package main

import (
	"fmt"
	"log"
	"os"
	"yards/controller"
	"yards/database"
	"yards/models"
	"yards/repository"
	"yards/routes"
	"yards/service"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	loadEnv()
	loadDatabase()
	autoMigrate()
	database.Seed()
	startServer()
}

func loadEnv() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}
}

func loadDatabase() {
	database.Connect()
}

func autoMigrate() {
	db := database.Database
	db.AutoMigrate(
		&models.Yard{},
		&models.Block{},
		&models.YardPlan{},
		&models.Placement{},
	)
}

func startServer() {
	db := database.Database
	router := gin.Default()

	// Repositories
	yardRepo := repository.NewYardRepository(db)
	blockRepo := repository.NewBlockRepository(db)
	planRepo := repository.NewPlanRepository(db)
	placementRepo := repository.NewPlacementRepository(db)

	// Services
	suggestionService := service.NewSuggestionService(yardRepo, planRepo, placementRepo)
	placementService := service.NewPlacementService(db, yardRepo, blockRepo, planRepo, placementRepo)
	pickupService := service.NewPickupService(db, yardRepo, placementRepo)

	yardCrudSvc := service.NewYardServiceCRUD(yardRepo)
	blockCrudSvc := service.NewBlockServiceCRUD(blockRepo)
	planCrudSvc := service.NewYardPlanServiceCRUD(planRepo)
	placementCrudSvc := service.NewPlacementCrudService() 

	// Controllers
	suggestionController := controller.NewSuggestionController(suggestionService)
	placementController := controller.NewPlacementController(placementService)
	pickupController := controller.NewPickupController(pickupService)

	yardCtl := controller.NewYardController(yardCrudSvc)
	blockCtl := controller.NewBlockController(blockCrudSvc)
	planCtl := controller.NewYardPlanController(planCrudSvc)
	placementCrudCtl := controller.NewPlacementCrudController(placementCrudSvc) 

	routes.RegisterRoutes(
		router,
		yardCtl,            
		blockCtl,            
		planCtl,             
		placementController,
		suggestionController,
		pickupController,
		placementCrudCtl,
	)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("Server running at port", port)
	router.Run(":" + port)
}
