package route

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/service/authsrv"
	"codebase-app/internal/core/service/countrysrv"
	"codebase-app/internal/core/service/excelfilesrv"
	"codebase-app/internal/core/service/leadsrv"
	"codebase-app/internal/core/service/membermanagementsrv"
	"codebase-app/internal/core/service/newslettersrv"
	"codebase-app/internal/core/service/productinquirysrv"
	"codebase-app/internal/core/service/productsrv"
	"codebase-app/internal/handler"
	m "codebase-app/internal/middleware"
	"codebase-app/internal/repositories/event"
	"codebase-app/internal/repositories/pg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	eventRepo := event.NewEventRepository(
		event.WithEmailPublisher(adapter.Adapters.EmailPublisher),
		event.WithExcelProductPublisher(adapter.Adapters.ExcelProductPublisher),
	)

	authRepo := pg.NewAuthRepository()
	productRepo := pg.NewProductRepository()
	countryRepo := pg.NewCountryRepository()
	productInquiryRepo := pg.NewProductInquiryRepository()
	leadRepo := pg.NewLeadRepository()
	excelFileRepo := pg.NewExcelProductRepository()
	memberManagementRepo := pg.NewMemberManagementRepository()
	newsletterRepo := pg.NewNewsletterRepository(eventRepo)

	authSrv := authsrv.NewAuthService(authRepo, eventRepo)
	productSrv := productsrv.NewProductService(productRepo)
	countrySrv := countrysrv.NewCountryService(countryRepo)
	productInquirySrv := productinquirysrv.NewProductInquiryService(productInquiryRepo, eventRepo, authRepo)
	leadSrv := leadsrv.NewProductService(leadRepo)
	excelProductSrv := excelfilesrv.NewExcelFileService(excelFileRepo, eventRepo)
	memberManagementSrv := membermanagementsrv.NewMemberManagementService(memberManagementRepo, eventRepo)
	newsletterSrv := newslettersrv.NewNewsletterService(newsletterRepo)

	authHandler := handler.NewAuthHandler(authSrv)
	productHandler := handler.NewProductHandler(productSrv)
	countryHandler := handler.NewCountryHandler(countrySrv)
	productInquiryHandler := handler.NewProductInquiryHandler(productInquirySrv)
	leadHandler := handler.NewLeadHandler(leadSrv)
	excelProductHandler := handler.NewExcelProductHandler(excelProductSrv)
	memberManagementHandler := handler.NewMemberManagementHandler(memberManagementSrv)
	newsletterHandler := handler.NewNewsletterHandler(newsletterSrv)

	api := app.Group("/api")

	// health check
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Auth
	auth := api.Group("/auth")
	auth.Post("/login", authHandler.Login)
	auth.Post("/register", authHandler.Register)
	auth.Post("/email-verification", m.AuthBearer, authHandler.EmailVerification)
	auth.Post("resend-verification", m.AuthBearer, authHandler.ResendEmailVerification)
	auth.Post("/forgot-password", authHandler.ForgotPassword)
	auth.Post("/validate-reset-password-token", authHandler.ValidateResetPasswordToken)
	auth.Post("/reset-password", authHandler.ResetPassword)
	auth.Get("/logout", authHandler.Logout)
	api.Get("/user/me", m.AuthBearer, authHandler.UserDetail)
	api.Patch("/user/update-password", m.AuthBearer, authHandler.UpdatePassword)
	api.Patch("/user/update-profile", m.AuthBearer, authHandler.UpdateProfile)

	// Product
	product := api.Group("/products")
	product.Get("/",
		m.GenerateLeadMiddleware,
		productHandler.GetAllProductList,
	)
	product.Get("/:slug_product", productHandler.GetProductDetail)
	api.Get("/product/suggestion", productHandler.GetProductSuggestions)

	api.Get("/admin/product", m.AuthBearer, productHandler.AdminProductList)
	api.Get("/admin/product/:ulid", m.AuthBearer, productHandler.AdminProductDetail)
	api.Delete("/admin/product/:ulid", m.AuthBearer, productHandler.AdminDeleteProduct)
	api.Post("/admin/product", m.AuthBearer, productHandler.AdminCreateProduct)
	api.Patch("/admin/product/:ulid", m.AuthBearer, productHandler.AdminUpdateProduct)

	// Country
	api.Group("/region/countries", countryHandler.FindAll)

	// Product Inquiry
	api.Post("/member/product/inquiry",
		m.AuthBearer,
		m.VerifiedEmailMiddleware,
		productInquiryHandler.CreateProductInquiry,
	)
	api.Post("/member/product/rfq", productInquiryHandler.CreateRFQ)
	api.Get("/product/hot", productInquiryHandler.GetHotProducts)

	api.Get("/admin/inquired-product", m.AuthBearer, productInquiryHandler.AdminProductInquiryList)
	api.Get("/admin/inquired-product/:ulid", m.AuthBearer, productInquiryHandler.AdminProductInquiryDetail)
	api.Patch("/admin/inquired-product/:ulid", m.AuthBearer, productInquiryHandler.AdminProductInquiryTakeAction)

	// Lead
	api.Get("/admin/lead", m.AuthBearer, leadHandler.LeadList)
	api.Get("/admin/lead/details/:ulid", m.AuthBearer, leadHandler.LeadDetail)

	// Excel Product
	api.Post("/admin/excel-management", m.AuthBearer, excelProductHandler.ImportAndSave)
	api.Patch("/admin/excel-management/:id", m.AuthBearer, excelProductHandler.ImportAndUpdate)
	api.Get("/admin/excel-management", m.AuthBearer, excelProductHandler.ExcelManagementList)
	api.Get("/admin/excel-management/:id", m.AuthBearer, excelProductHandler.ExcelManagementDetail)
	api.Delete("/admin/excel-management/:id", m.AuthBearer, excelProductHandler.ExcelManagementDelete)

	// member management
	api.Get("/admin/member", m.AuthBearer, memberManagementHandler.MemberList)
	api.Get("/admin/member/:ulid", m.AuthBearer, memberManagementHandler.MemberDetail)
	api.Delete("/admin/member/:ulid", m.AuthBearer, memberManagementHandler.DeleteMember)
	api.Post("/admin/member", m.AuthBearer, memberManagementHandler.CreateMember)
	api.Patch("/admin/member/:ulid", m.AuthBearer, memberManagementHandler.UpdateMember)

	// Newsletter
	api.Post("/admin/newsletter", m.AuthBearer, newsletterHandler.CreateNewsletter)
	api.Get("/admin/newsletter", m.AuthBearer, newsletterHandler.NewsletterList)
	api.Get("/admin/newsletter/:id", m.AuthBearer, newsletterHandler.NewsletterDetail)
	api.Patch("/admin/newsletter/:id", m.AuthBearer, newsletterHandler.UpdateNewsletter)
	api.Delete("/admin/newsletter/:id", m.AuthBearer, newsletterHandler.DeleteNewsletter)
	api.Post("/admin/newsletter/send", m.AuthBearer, newsletterHandler.SendNewsletter)

	// fallback route
	app.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Route not found"))
	})
}
