package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go-backend/internal/handler"
	"go-backend/internal/middleware"
	"go-backend/internal/repository"
	"go-backend/internal/service"

	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// tryLoadEnv tries several likely locations for a .env file and loads the first one it finds.
// It also checks an explicit ENV_PATH environment variable if present.
func tryLoadEnv() {
	// 1) If ENV_PATH set explicitly, try that first
	envPath := os.Getenv("ENV_PATH")
	if envPath != "" {
		if _, err := os.Stat(envPath); err == nil {
			if err := godotenv.Load(envPath); err == nil {
				log.Printf(".env loaded from ENV_PATH: %s", envPath)
				return
			}
		}
	}

	// 2) Search upward from current working directory up to N parents
	cwd, _ := os.Getwd()
	maxDepth := 6
	for i := 0; i <= maxDepth; i++ {
		try := filepath.Join(strings.Repeat(".."+string(filepath.Separator), i)+".env")
		// Resolve relative to cwd
		path := filepath.Clean(filepath.Join(cwd, try))
		if _, err := os.Stat(path); err == nil {
			if err := godotenv.Load(path); err == nil {
				log.Printf(".env loaded from: %s", path)
				return
			}
		}
	}

	// 3) Check executable directory (helpful if running as binary)
	if exe, err := os.Executable(); err == nil {
		exedir := filepath.Dir(exe)
		path := filepath.Join(exedir, ".env")
		if _, err := os.Stat(path); err == nil {
			if err := godotenv.Load(path); err == nil {
				log.Printf(".env loaded from exe dir: %s", path)
				return
			}
		}
		// also check parent of exe dir
		pathParent := filepath.Join(exedir, "..", ".env")
		if _, err := os.Stat(pathParent); err == nil {
			if err := godotenv.Load(pathParent); err == nil {
				log.Printf(".env loaded from exe parent dir: %s", pathParent)
				return
			}
		}
	}

	// 4) Last attempt: try simple names in CWD (godotenv.Load() with no args tries ".env" in cwd)
	if err := godotenv.Load(); err == nil {
		log.Println(".env loaded from current working directory (default .env)")
		return
	}

	// nothing found — keep behavior of original code but be explicit in log
	log.Println("No .env file loaded from searched locations (ok if environment variables are set externally).")
}

// isOriginAllowed checks if a given origin exists in the allow list.
// Returns true if origin is non-empty and present in allowList.
func isOriginAllowed(origin string, allowList []string) bool {
	if origin == "" {
		return false
	}
	for _, a := range allowList {
		if a == origin {
			return true
		}
	}
	return false
}

func main() {
	// Robust env loading
	tryLoadEnv()

	// Debug/logging for SendGrid envs (useful while debugging email behavior)
	if osKey := os.Getenv("SENDGRID_API_KEY"); osKey == "" {
		log.Println("SENDGRID_API_KEY not set; emails will be printed to server logs (dev fallback).")
	} else {
		log.Println("SENDGRID_API_KEY is set (not printing key).")
	}
	if from := os.Getenv("SENDGRID_FROM_EMAIL"); from == "" {
		log.Println("SENDGRID_FROM_EMAIL not set; emails will be printed to server logs (dev fallback).")
	} else {
		log.Println("SENDGRID_FROM_EMAIL is set to a value (not printing).")
	}

	// Connect to DB using environment variables (ConnectDBFromEnv will prefer DATABASE_URL if present)
	db, err := repository.ConnectDBFromEnv()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Optional extra ping (ConnectDBFromEnv already pings)
	if err := db.Ping(); err != nil {
		log.Fatal("Database ping failed:", err)
	}

	// ===== Existing services and handlers (unchanged) =====
	dbService := &repository.DBService{DB: db}
	middleware.SetDB(dbService)

	loginService := &service.LoginService{DBService: dbService}
	signUpRepo := &repository.SignUpDBService{DB: db}
	signUpService := &service.SignUpService{DB: signUpRepo}
	signUpHandler := &handler.SignUpHandler{SignUpService: signUpService}

	loginHandler := &handler.LoginHandler{
		LoginService: loginService,
		SignUpDB:     signUpRepo,
	}

	authHandler := &handler.AuthHandler{SignUpDB: signUpRepo}

	// Public tours service & repo (used for listing)
	toursRepo := repository.NewToursRepository(db)
	toursService := service.NewToursService(toursRepo)
	toursHandler := handler.NewToursHandler(toursService)

	// Admin services/repos (used for admin add/delete)
	adminToursRepo := repository.NewAdminToursRepository(db)
	adminToursService := service.NewAdminToursService(adminToursRepo)
	adminToursHandler := handler.NewAdminToursHandler(adminToursService)

	saRepo := &repository.SuperAdminUserRepo{DB: db}
	coRepo := &repository.CompanyRepo{DB: db}

	saSvc := &service.SuperAdminUserService{
		UserRepo:    saRepo,
		CompanyRepo: coRepo,
	}
	saHandler := &handler.SuperAdminUserHandler{Svc: saSvc}
	companyHandler := &handler.CompanyHandler{Repo: coRepo}

	bookingsRepo := repository.NewBookingsRepository(db)
	bookingsService := service.NewBookingsService(bookingsRepo)
	bookingsHandler := handler.NewBookingsHandler(bookingsService)

	adminBookingRepo := repository.NewAdminBookingRepository(db)
	adminBookingService := service.NewAdminBookingService(adminBookingRepo)
	adminBookingHandler := handler.NewAdminBookingHandler(adminBookingService)

	adminPaymentRepo := repository.NewAdminPaymentRepository(db)
	adminPaymentService := service.NewAdminPaymentService(adminPaymentRepo)
	adminPaymentHandler := handler.NewAdminPaymentHandler(adminPaymentService)

	// NEW: Dashboard Aggregation
	dashboardService := service.NewAdminDashboardService(
		adminPaymentRepo,
		adminBookingRepo,
		adminToursRepo,
	)
	dashboardHandler := handler.NewAdminDashboardHandler(dashboardService)

	// ===== Router setup =====
	router := gin.Default()

	// Read CLIENT_URL from env (recommended to set this on Leapcell to your Vercel URL)
	allowedOrigin := os.Getenv("CLIENT_URL")
	if allowedOrigin == "" {
		allowedOrigin = "http://localhost:5173"
	}

	// Ensure the Vercel frontend origin is permitted as a fallback
	vercelOrigin := "https://tourconnect-sepia.vercel.app"

	// Build allow list (include allowedOrigin and vercelOrigin if different)
	allowList := []string{allowedOrigin}
	if allowedOrigin != vercelOrigin {
		allowList = append(allowList, vercelOrigin)
	}

	// CORS middleware: allow origins from the allowList
	// NOTE: added X-Company-Id and X-Requested-With to AllowHeaders to match frontend requests
	router.Use(cors.New(cors.Config{
		AllowOrigins:     allowList,
		AllowOriginFunc:  func(origin string) bool { return isOriginAllowed(origin, allowList) },
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-User-Email", "X-Company-Id", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// IMPORTANT: Some platforms (proxies/serverless) do not forward OPTIONS requests to your app.
	// Add a catch-all OPTIONS handler that responds with appropriate CORS headers for preflight.
	router.OPTIONS("/*path", func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		// Only echo the origin if it's explicitly allowed
		if isOriginAllowed(origin, allowList) {
			c.Header("Access-Control-Allow-Origin", origin)
		} else {
			// fallback: explicitly set the primary allowed origin (helps some clients)
			c.Header("Access-Control-Allow-Origin", allowedOrigin)
		}
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		// include X-Company-Id and X-Requested-With here too
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-User-Email, X-Company-Id, X-Requested-With")
		c.Header("Access-Control-Allow-Credentials", "true")
		// no body for preflight
		c.Status(http.StatusNoContent)
	})

	// Optional: Add a lightweight middleware to echo CORS headers on normal requests too
	// This helps when proxies partially strip headers or for debugging in production
	router.Use(func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if isOriginAllowed(origin, allowList) {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			// also advertise allowed headers (helpful for some browsers/tools)
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-User-Email, X-Company-Id, X-Requested-With")
		}
		c.Next()
	})

	// Public routes
	router.GET("/api/companies", companyHandler.ListCompanies)

	// Super-admin routes
	sa := router.Group("/api/superadmin")
	// ---- FIX: ensure AuthMiddleware runs first so context keys (user_is_superadmin etc) are set ----
	sa.Use(middleware.AuthMiddleware(dbService), middleware.SuperAdminOnly())
	{
		sa.GET("/users", saHandler.ListUsers)
		sa.PUT("/users/:id/role", saHandler.UpdateUserRole)
		sa.DELETE("/users/:id", saHandler.DeleteUser)
	}

	// Keep existing static uploads handler (dev fallback) — this will not be used for tours once admin create route uploads to Supabase
	router.Static("/uploads", "./uploads")

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	router.POST("/api/login", loginHandler.Login)
	router.POST("/api/signup", signUpHandler.SignUp)

	router.GET("/verify", authHandler.VerifyEmail)
	router.POST("/verify-code", authHandler.VerifyCode)
	router.POST("/refresh", authHandler.Refresh)
	router.POST("/logout", authHandler.Logout)

	// Tours routes:
	// - Public listing (customers)
	router.GET("/api/tours", middleware.AuthMiddleware(dbService), toursHandler.GetTours)
	// - Create tour: route the frontend POST /api/tours to the admin handler that uploads to Supabase
	router.POST("/api/tours", middleware.AuthMiddleware(dbService), middleware.RequireRoles("admin"), adminToursHandler.Create)

	// Bookings
	router.POST("/api/bookings", bookingsHandler.CreateBooking)
	router.GET("/api/bookings/:email", bookingsHandler.GetBookingsByUser)
	router.PATCH("/api/bookings/:id/cancel", bookingsHandler.CancelBooking)

	// Admin booking routes
	router.GET("/api/admin/bookings", middleware.AuthMiddleware(dbService), middleware.RequireRoles("admin"), adminBookingHandler.GetAll)
	router.DELETE("/api/admin/bookings/:id", middleware.AuthMiddleware(dbService), middleware.RequireRoles("admin"), adminBookingHandler.Delete)
	router.GET("/api/admin/bookings/export", middleware.AuthMiddleware(dbService), middleware.RequireRoles("admin"), adminBookingHandler.Export)
	router.PATCH("/api/admin/bookings/:id", middleware.AuthMiddleware(dbService), middleware.RequireRoles("admin"), adminBookingHandler.Patch)
	router.PUT("/api/admin/bookings/:id/status", middleware.AuthMiddleware(dbService), middleware.RequireRoles("admin"), adminBookingHandler.UpdateStatus)

	// Admin tours management (list/export/delete)
	router.GET("/api/admin/my-tours", middleware.AuthMiddleware(dbService), middleware.RequireRoles("admin"), adminToursHandler.GetAll)
	router.DELETE("/api/admin/my-tours/:id", middleware.AuthMiddleware(dbService), middleware.RequireRoles("admin"), adminToursHandler.Delete)
	router.GET("/api/admin/my-tours/export", middleware.AuthMiddleware(dbService), middleware.RequireRoles("admin"), adminToursHandler.Export)
	// Optional duplicate admin POST if you prefer admin path (frontend can use either):
	router.POST("/api/admin/my-tours", middleware.AuthMiddleware(dbService), middleware.RequireRoles("admin"), adminToursHandler.Create)

	// payments (existing)
	router.GET("/api/payments", middleware.AuthMiddleware(dbService), middleware.RequireRoles("admin"), adminPaymentHandler.GetAll)
	router.POST("/api/payments", middleware.AuthMiddleware(dbService), middleware.RequireRoles("admin"), adminPaymentHandler.Create)
	router.PUT("/api/payments/:id/update", middleware.AuthMiddleware(dbService), middleware.RequireRoles("admin"), adminPaymentHandler.Update)
	router.PUT("/api/payments/:id/verify", middleware.AuthMiddleware(dbService), middleware.RequireRoles("admin"), adminPaymentHandler.Verify)
	router.DELETE("/api/payments/:id", middleware.AuthMiddleware(dbService), middleware.RequireRoles("admin"), adminPaymentHandler.Delete)
	router.GET("/api/payments/export", middleware.AuthMiddleware(dbService), middleware.RequireRoles("admin"), adminPaymentHandler.Export)

	// NEW DASHBOARD API
	router.GET("/api/admin/dashboard", middleware.AuthMiddleware(dbService), middleware.RequireRoles("admin"), dashboardHandler.GetDashboard)

	// Get PORT from environment (Render/Railway/Fly.io set this automatically)
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000" // fallback for local dev
	}

	fmt.Printf("All APIs running on :%s\n", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
