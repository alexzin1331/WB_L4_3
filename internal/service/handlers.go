package service

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"WB_L2_17/internal/storage"
	"WB_L2_17/models"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Server represents the HTTP server and contains business logic handlers
type Server struct {
	calendarService *storage.Storage // storage manager for calendar events
	notifications   *storage.NotificationStorage
	asyncLogger     *AsyncLogger
}

var (
	logFile *os.File // file handle for request logging
)

// initRequestLogger initializes the log file for HTTP request logging
func initRequestLogger() {
	var err error
	logFile, err = os.OpenFile("http_requests.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("failed to initialize request logger: %v", err)
	}
}

// NewRouter creates and configures a new Gin router with all endpoints
func NewRouter(ns *storage.NotificationStorage, calendarService *storage.Storage) *gin.Engine {
	server := &Server{
		calendarService: calendarService,
		notifications: ns,
		 asyncLogger: NewAsyncLogger(100),
		}
	router := gin.Default()

	initRequestLogger()

	// start async logger
	stop := make(chan struct{})
	server.asyncLogger.Start(stop)

	// register middleware
	router.Use(func(c *gin.Context) {
		c.Set("asyncLogger", server.asyncLogger)
		c.Next()
	})
	router.Use(requestLoggerMiddleware())
	router.Use(RequestLoggerToFileMiddleware())

	// API documentation endpoint
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// event management endpoints
	router.POST("/create_event", server.handleCreateEvent)
	router.POST("/update_event", server.handleUpdateEvent)
	router.POST("/delete_event", server.handleDeleteEvent)

	// event query endpoints
	router.GET("/events_for_day", server.handleGetDayEvents)
	router.GET("/events_for_week", server.handleGetWeekEvents)
	router.GET("/events_for_month", server.handleGetMonthEvents)
	router.GET("/health", server.handleGetNotification)

	// metrics endpoint for Prometheus
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	return router
}

// @Summary Create new event
// @Description Creates a new calendar event for specified user
// @Tags events
// @Accept json,x-www-form-urlencoded
// @Produce json
// @Param event body models.CreateEventRequest true "Event details"
// @Success 200 {object} models.Response "Event created successfully"
// @Failure 400 {object} models.Response "Invalid request parameters"
// @Failure 500 {object} models.Response "Internal server error"
// @Router /create_event [post]
func (s *Server) handleCreateEvent(c *gin.Context) {
	var request models.CreateEventRequest
	ctx := context.Background()
	// Accept JSON or form
	if err := c.ShouldBindJSON(&request); err != nil {
		if err := c.ShouldBind(&request); err != nil {
			c.JSON(http.StatusBadRequest, models.Response{Error: "invalid request: " + err.Error()})
			return
		}
	}
	date, err := time.Parse("2006-01-02", request.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Response{Error: "invalid date"})
		return
	}

	if request.Text == "" {
		c.JSON(http.StatusBadRequest, models.Response{Error: "event text cannot be empty"})
		return
	}

	s.notifications.CreateNotification(models.Notification{
		UserID: request.UserID,
		Date:   date,
		Text:   request.Text,
		Title:  request.Title,
	})
	if err := s.calendarService.CreateEvent(ctx, request); err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.Response{Result: "event created"})
}

// @Summary Update existing event
// @Description Updates an existing calendar event
// @Tags events
// @Accept json,x-www-form-urlencoded
// @Produce json
// @Param event body models.UpdateEventRequest true "Updated event details"
// @Success 200 {object} models.Response "Event updated successfully"
// @Failure 400 {object} models.Response "Invalid request parameters"
// @Failure 503 {object} models.Response "Service unavailable"
// @Router /update_event [post]
func (s *Server) handleUpdateEvent(c *gin.Context) {
	var request models.UpdateEventRequest
	// Accept JSON or form
	if err := c.ShouldBindJSON(&request); err != nil {
		if err := c.ShouldBind(&request); err != nil {
			c.JSON(http.StatusBadRequest, models.Response{Error: "invalid request: " + err.Error()})
			return
		}
	}

	if _, err := time.Parse("2006-01-02", request.Date); err != nil {
		c.JSON(http.StatusBadRequest, models.Response{Error: "invalid date"})
		return
	}

	if err := s.calendarService.UpdateEvent(c.Request.Context(), request); err != nil {
		// Business logic error => 503
		c.JSON(http.StatusServiceUnavailable, models.Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.Response{Result: "event updated"})
}

// @Summary Delete event
// @Description Deletes an existing calendar event by ID or by user_id and date
// @Tags events
// @Accept json,x-www-form-urlencoded
// @Produce json
// @Param event body models.DeleteEventRequest true "Event deletion parameters"
// @Success 200 {object} models.Response "Event deleted successfully"
// @Failure 400 {object} models.Response "Invalid request parameters"
// @Failure 503 {object} models.Response "Service unavailable"
// @Router /delete_event [post]
func (s *Server) handleDeleteEvent(c *gin.Context) {
	var request models.DeleteEventRequest
	// Accept JSON or form
	if err := c.ShouldBindJSON(&request); err != nil {
		if err := c.ShouldBind(&request); err != nil {
			c.JSON(http.StatusBadRequest, models.Response{Error: "invalid request: " + err.Error()})
			return
		}
	}

	if request.ID == 0 {
		if request.Date == "" {
			c.JSON(http.StatusBadRequest, models.Response{Error: "id or date is required"})
			return
		}
		if _, err := time.Parse("2006-01-02", request.Date); err != nil {
			c.JSON(http.StatusBadRequest, models.Response{Error: "invalid date"})
			return
		}
	}

	if err := s.calendarService.DeleteEvent(c.Request.Context(), request); err != nil {
		c.JSON(http.StatusServiceUnavailable, models.Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.Response{Result: "event deleted"})
}

// @Summary Get daily events
// @Description Returns all events for specified user on given day
// @Tags events
// @Accept json
// @Produce json
// @Param user_id query int true "User ID"
// @Param date query string true "Date in YYYY-MM-DD format"
// @Success 200 {object} models.Response{result=[]models.Event} "List of events"
// @Failure 400 {object} models.Response "Invalid request parameters"
// @Failure 500 {object} models.Response "Internal server error"
// @Router /events_for_day [get]
func (s *Server) handleGetDayEvents(c *gin.Context) {
	s.handleGetEvents(c, 0) // 0 days means single day
}

// @Summary Get weekly events
// @Description Returns all events for specified user in week containing given date
// @Tags events
// @Accept json
// @Produce json
// @Param user_id query int true "User ID"
// @Param date query string true "Start date in YYYY-MM-DD format"
// @Success 200 {object} models.Response{result=[]models.Event} "List of events"
// @Failure 400 {object} models.Response "Invalid request parameters"
// @Failure 500 {object} models.Response "Internal server error"
// @Router /events_for_week [get]
func (s *Server) handleGetWeekEvents(c *gin.Context) {
	s.handleGetEvents(c, 7) // 7 days = 1 week
}

// @Summary Get monthly events
// @Description Returns all events for specified user in month containing given date
// @Tags events
// @Accept json
// @Produce json
// @Param user_id query int true "User ID"
// @Param date query string true "Start date in YYYY-MM-DD format"
// @Success 200 {object} models.Response{result=[]models.Event} "List of events"
// @Failure 400 {object} models.Response "Invalid request parameters"
// @Failure 500 {object} models.Response "Internal server error"
// @Router /events_for_month [get]
func (s *Server) handleGetMonthEvents(c *gin.Context) {
	s.handleGetEvents(c, 30)
}

// handleGetEvents is a helper method for event query handlers
func (s *Server) handleGetEvents(c *gin.Context, days int) {
	// extract and validate user ID
	userID, err := strconv.Atoi(c.Query("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Response{Error: "invalid user_id"})
		return
	}

	// extract and validate date
	startDateStr := c.Query("date")
	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Response{Error: "invalid date"})
		return
	}

	end := startDate
	switch days {
	case 0:
		// single day
	case 7:
		// week: Monday..Sunday containing startDate
		weekday := int(startDate.Weekday())
		if weekday == 0 { // Sunday
			weekday = 7
		}
		monday := startDate.AddDate(0, 0, -(weekday - 1))
		end = monday.AddDate(0, 0, 6)
		startDate = monday
	case 30:
		// month containing startDate
		first := time.Date(startDate.Year(), startDate.Month(), 1, 0, 0, 0, 0, time.UTC)
		last := first.AddDate(0, 1, -1)
		startDate = first
		end = last
	default:
		end = startDate.AddDate(0, 0, days)
	}

	events, err := s.calendarService.GetEventsForPeriod(c.Request.Context(), models.EventsForPeriodRequest{
		UserID:    userID,
		StartDate: startDate.Format("2006-01-02"),
		EndDate:   end.Format("2006-01-02"),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.Response{Result: events})
}

// requestLoggerMiddleware logs HTTP requests to stdout
func requestLoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()
		method := c.Request.Method
		path := c.Request.URL.Path

		// log request start
		log.Printf("started %s %s", method, path)

		// process request
		c.Next()

		// log request completion
		duration := time.Since(startTime)
		status := c.Writer.Status()
		log.Printf("completed %s %s - status %d - duration %v",
			method, path, status, duration)
	}
}

// @Summary Get health status
// @Description Returns current notifications (health check endpoint)
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "Notification list"
// @Router /health [get]
func (s *Server) handleGetNotification(c *gin.Context) {
	ns := s.notifications.GetNotifications()
	c.JSON(http.StatusOK, gin.H{"result": ns})
}
