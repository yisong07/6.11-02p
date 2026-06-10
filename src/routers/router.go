package routers

import (
	"github.com/labstack/echo/v4"

	"shortvideo-script-api/src/handlers"
)

func SetupRouter(e *echo.Echo) {
	scriptParagraphHandler := handlers.NewScriptParagraphHandler()
	storyboardCardHandler := handlers.NewStoryboardCardHandler()
	sceneHandler := handlers.NewSceneHandler()
	propListHandler := handlers.NewPropListHandler()
	actorScheduleHandler := handlers.NewActorScheduleHandler()
	deliveryClipHandler := handlers.NewDeliveryClipHandler()
	reshootRequestHandler := handlers.NewReshootRequestHandler()
	shortVideoRecordHandler := handlers.NewShortVideoRecordHandler()
	statisticsHandler := handlers.NewStatisticsHandler()
	anomalyDetectionHandler := handlers.NewAnomalyDetectionHandler()
	batchImportHandler := handlers.NewBatchImportHandler()
	ruleConfigHandler := handlers.NewRuleConfigHandler()
	auditSnapshotHandler := handlers.NewAuditSnapshotHandler()

	api := e.Group("/api/v1")

	scriptParagraphs := api.Group("/script-paragraphs")
	scriptParagraphs.POST("", scriptParagraphHandler.Create)
	scriptParagraphs.GET("", scriptParagraphHandler.List)
	scriptParagraphs.GET("/:id", scriptParagraphHandler.GetByID)
	scriptParagraphs.PUT("/:id", scriptParagraphHandler.Update)
	scriptParagraphs.DELETE("/:id", scriptParagraphHandler.Delete)
	scriptParagraphs.POST("/status-transition", scriptParagraphHandler.TransitionStatus)

	storyboardCards := api.Group("/storyboard-cards")
	storyboardCards.POST("", storyboardCardHandler.Create)
	storyboardCards.GET("", storyboardCardHandler.List)
	storyboardCards.GET("/:id", storyboardCardHandler.GetByID)
	storyboardCards.PUT("/:id", storyboardCardHandler.Update)
	storyboardCards.DELETE("/:id", storyboardCardHandler.Delete)
	storyboardCards.POST("/split", storyboardCardHandler.SplitFromScriptParagraph)

	scenes := api.Group("/scenes")
	scenes.POST("", sceneHandler.Create)
	scenes.GET("", sceneHandler.List)
	scenes.GET("/:id", sceneHandler.GetByID)
	scenes.PUT("/:id", sceneHandler.Update)
	scenes.DELETE("/:id", sceneHandler.Delete)

	propLists := api.Group("/prop-lists")
	propLists.POST("", propListHandler.Create)
	propLists.GET("", propListHandler.List)
	propLists.GET("/:id", propListHandler.GetByID)
	propLists.PUT("/:id", propListHandler.Update)
	propLists.DELETE("/:id", propListHandler.Delete)

	actorSchedules := api.Group("/actor-schedules")
	actorSchedules.POST("", actorScheduleHandler.Create)
	actorSchedules.GET("", actorScheduleHandler.List)
	actorSchedules.GET("/:id", actorScheduleHandler.GetByID)
	actorSchedules.PUT("/:id", actorScheduleHandler.Update)
	actorSchedules.DELETE("/:id", actorScheduleHandler.Delete)

	deliveryClips := api.Group("/delivery-clips")
	deliveryClips.POST("", deliveryClipHandler.Create)
	deliveryClips.GET("", deliveryClipHandler.List)
	deliveryClips.GET("/:id", deliveryClipHandler.GetByID)
	deliveryClips.PUT("/:id", deliveryClipHandler.Update)
	deliveryClips.DELETE("/:id", deliveryClipHandler.Delete)

	reshootRequests := api.Group("/reshoot-requests")
	reshootRequests.POST("", reshootRequestHandler.Create)
	reshootRequests.GET("", reshootRequestHandler.List)
	reshootRequests.GET("/:id", reshootRequestHandler.GetByID)
	reshootRequests.PUT("/:id", reshootRequestHandler.Update)
	reshootRequests.DELETE("/:id", reshootRequestHandler.Delete)

	shortVideoRecords := api.Group("/short-video-records")
	shortVideoRecords.POST("", shortVideoRecordHandler.Create)
	shortVideoRecords.GET("", shortVideoRecordHandler.List)
	shortVideoRecords.GET("/:id", shortVideoRecordHandler.GetByID)
	shortVideoRecords.PUT("/:id", shortVideoRecordHandler.Update)
	shortVideoRecords.DELETE("/:id", shortVideoRecordHandler.Delete)

	statistics := api.Group("/statistics")
	statistics.GET("/completion-rate", statisticsHandler.CalculateCompletionRate)
	statistics.GET("/priority", statisticsHandler.CalculatePriority)

	anomaly := api.Group("/anomaly")
	anomaly.GET("/detect", anomalyDetectionHandler.DetectAnomaly)
	anomaly.GET("/archive-blocking", anomalyDetectionHandler.CheckArchiveBlocking)

	batch := api.Group("/batch")
	batch.POST("/import", batchImportHandler.Import)

	rules := api.Group("/rules")
	rules.POST("", ruleConfigHandler.Create)
	rules.GET("", ruleConfigHandler.List)
	rules.GET("/:id", ruleConfigHandler.GetByID)
	rules.GET("/name/:name", ruleConfigHandler.GetByName)
	rules.PUT("/:id", ruleConfigHandler.Update)
	rules.DELETE("/:id", ruleConfigHandler.Delete)
	rules.GET("/active", ruleConfigHandler.GetActiveRules)

	audit := api.Group("/audit")
	audit.GET("", auditSnapshotHandler.List)
	audit.GET("/:id", auditSnapshotHandler.GetByID)
	audit.GET("/:id/rollback-hint", auditSnapshotHandler.GetRollbackHint)
	audit.GET("/entity/:entity_type/:entity_id", auditSnapshotHandler.GetByEntity)
	audit.GET("/entity/:entity_type/:entity_id/history", auditSnapshotHandler.GetEntityHistory)
}