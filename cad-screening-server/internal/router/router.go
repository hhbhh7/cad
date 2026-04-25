package router

import (
	"os"

	"cad-screening/internal/audit"
	"cad-screening/internal/config"
	"cad-screening/internal/handler"
	"cad-screening/internal/middleware"
	"cad-screening/internal/service"
	"cad-screening/internal/task"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Setup(cfg *config.Config, db *gorm.DB, pool *task.Pool, auditSvc *audit.Service) *gin.Engine {
	gin.SetMode(cfg.Server.Mode)
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.Cors())

	_ = os.MkdirAll(cfg.Upload.Dir, 0755)
	r.Static("/static", cfg.Upload.Dir)

	authSvc := &service.AuthService{DB: db, Secret: cfg.JWT.Secret, ExpH: cfg.JWT.ExpireHour}
	patientSvc := &service.PatientService{DB: db}
	algoSvc := service.NewAlgorithmService(cfg.Algorithm.BaseURL)
	screeningSvc := &service.ScreeningService{
		DB:            db,
		Algo:          algoSvc,
		PublicBaseURL: cfg.Upload.PublicBase,
		Pool:          pool,
		Audit:         auditSvc,
	}

	ah := &handler.AuthHandler{Svc: authSvc, Audit: auditSvc}
	ph := &handler.PatientHandler{Svc: patientSvc}
	sh := &handler.ScreeningHandler{Svc: screeningSvc}
	uh := &handler.UploadHandler{
		DB:           db,
		UploadDir:    cfg.Upload.Dir,
		PublicBase:   cfg.Upload.PublicBase,
		ScreeningSvc: screeningSvc,
	}
	dh := &handler.DashboardHandler{Screening: screeningSvc, DB: db}
	userSvc := &service.UserService{DB: db}
	uhAdmin := &handler.AdminUserHandler{Svc: userSvc}
	mh := &handler.MetricsHandler{Pool: pool}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	// 任务池实时指标（用于排查 + 论文性能图）
	r.GET("/metrics/tasks", mh.TaskStats)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/auth/hospitals", ah.ListHospitals)
		v1.POST("/auth/login", ah.Login)
	}

	auth := v1.Group("")
	auth.Use(middleware.JWTAuth(cfg.JWT.Secret))
	// 写操作自动审计（GET 不记录）
	if auditSvc != nil {
		auth.Use(middleware.Audit(auditSvc))
	}
	{
		auth.GET("/dashboard/stats", dh.Stats)

		auth.GET("/patients", ph.List)
		auth.GET("/patients/:id", ph.Detail)
		auth.POST("/patients", ph.Create)
		auth.PUT("/patients/:id", ph.Update)
		auth.DELETE("/patients/:id", ph.Delete)
		auth.POST("/patients/:id/medical-history", ph.SaveMedicalHistory)
		auth.POST("/patients/:id/medication", ph.SaveMedication)

		auth.GET("/screenings", sh.List)
		auth.GET("/screenings/:id", sh.Detail)
		auth.GET("/screenings/:id/task", sh.TaskStatus) // 异步任务状态轮询
		auth.POST("/screenings", sh.Create)
		auth.PUT("/screenings/:id/clinical", sh.SaveClinical)
		auth.POST("/screenings/:id/images", uh.UploadScreeningImage)
		auth.DELETE("/screenings/:id/images/:img_id", uh.DeleteScreeningImage)
		auth.POST("/screenings/:id/submit", sh.Submit)
		auth.POST("/screenings/:id/review", sh.Review)

		auth.POST("/upload", uh.Upload)

		admin := auth.Group("/admin")
		admin.Use(middleware.RequireRole(1))
		{
			admin.GET("/users", uhAdmin.List)
			admin.POST("/users", uhAdmin.Create)
			admin.PUT("/users/:id", uhAdmin.Update)
			admin.DELETE("/users/:id", uhAdmin.Delete)
			admin.PUT("/users/:id/password", uhAdmin.ResetPassword)
		}
	}

	return r
}
