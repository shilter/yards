package routes

import (
	"github.com/gin-gonic/gin"
	"yards/controller"
)

func RegisterRoutes(
	r *gin.Engine,

	yard *controller.YardController,
	block *controller.BlockController,
	plan *controller.YardPlanController,

	placement *controller.PlacementController,
	suggestion *controller.SuggestionController,
	pickup *controller.PickupController,

	placementCrud *controller.PlacementCrudController,
) {

	api := r.Group("/api")

	yards := api.Group("/yards")
	{
		yards.GET("/", yard.List)
		yards.GET("/:id", yard.Get)
		yards.POST("/", yard.Create)
		yards.PUT("/:id", yard.Update)
		yards.DELETE("/:id", yard.Delete)
	}

	blocks := api.Group("/blocks")
	{
		blocks.GET("/", block.List)
		blocks.GET("/:id", block.Get)
		blocks.POST("/", block.Create)
		blocks.PUT("/:id", block.Update)
		blocks.DELETE("/:id", block.Delete)
	}

	plans := api.Group("/yard_plans")
	{
		plans.GET("/", plan.List)
		plans.GET("/:id", plan.Get)
		plans.POST("/", plan.Create)
		plans.PUT("/:id", plan.Update)
		plans.DELETE("/:id", plan.Delete)
	}

	placements := api.Group("/placements")
	{
		placements.GET("/", placementCrud.List)
		placements.GET("/:id", placementCrud.Get)
		placements.DELETE("/:id", placementCrud.Delete)
	}

	api.GET("/yard_blocks/:yard_id", block.ListByYard)
	api.POST("/suggestion", suggestion.Suggestion)
	api.POST("/placement", placement.Place)
	api.POST("/pickup", pickup.Pickup)
}
