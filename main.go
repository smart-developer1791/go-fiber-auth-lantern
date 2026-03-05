package main

import (
	"log"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/glebarez/sqlite"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/session"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	ID        uint      `gorm:"primarykey"`
	Email     string    `gorm:"unique;not null"`
	Phone     string    `gorm:"unique"`
	Password  string    `gorm:"not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationResponse struct {
	Valid   bool              `json:"valid"`
	Errors  []ValidationError `json:"errors"`
	Strength int              `json:"strength,omitempty"`
}

var (
	db    *gorm.DB
	store *session.Store
)

func main() {
	var err error
	db, err = gorm.Open(sqlite.Open("lantern_auth.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}

	db.AutoMigrate(&User{})
	seedDefaultUser()

	store = session.New(session.Config{
		Expiration:     24 * time.Hour,
		CookieSecure:   false,
		CookieHTTPOnly: true,
	})

	app := fiber.New(fiber.Config{
		Views: nil,
	})

	app.Use(logger.New())

	app.Get("/", func(c *fiber.Ctx) error {
		return c.Redirect("/login")
	})

	app.Get("/login", renderLogin)
	app.Get("/register", renderRegister)
	app.Get("/dashboard", authMiddleware, renderDashboard)

	app.Post("/api/login", handleLogin)
	app.Post("/api/register", handleRegister)
	app.Post("/api/logout", handleLogout)

	app.Post("/api/validate/email", validateEmail)
	app.Post("/api/validate/password", validatePassword)
	app.Post("/api/validate/phone", validatePhone)

	log.Println("Lantern Festival Auth running on :3000")
	log.Fatal(app.Listen(":3000"))
}

func seedDefaultUser() {
	var count int64
	db.Model(&User{}).Count(&count)
	if count == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("demo123456"), bcrypt.DefaultCost)
		db.Create(&User{
			Email:    "demo@lantern.festival",
			Phone:    "+1 (555) 888-8888",
			Password: string(hashedPassword),
		})
		log.Println("Default user created: demo@lantern.festival / demo123456")
	}
}

func renderLogin(c *fiber.Ctx) error {
	return c.Type("html").SendFile("./templates/login.html")
}

func renderRegister(c *fiber.Ctx) error {
	return c.Type("html").SendFile("./templates/register.html")
}

func renderDashboard(c *fiber.Ctx) error {
	return c.Type("html").SendFile("./templates/dashboard.html")
}

func authMiddleware(c *fiber.Ctx) error {
	sess, err := store.Get(c)
	if err != nil {
		return c.Redirect("/login")
	}

	userID := sess.Get("user_id")
	if userID == nil {
		return c.Redirect("/login")
	}

	return c.Next()
}

func handleLogin(c *fiber.Ctx) error {
	type LoginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request format",
		})
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	var user User
	if err := db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"message": "Invalid email or password",
		})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"message": "Invalid email or password",
		})
	}

	sess, _ := store.Get(c)
	sess.Set("user_id", user.ID)
	sess.Set("user_email", user.Email)
	sess.Save()

	return c.JSON(fiber.Map{
		"success":  true,
		"message":  "Welcome to the Lantern Festival",
		"redirect": "/dashboard",
	})
}

func handleRegister(c *fiber.Ctx) error {
	type RegisterRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Phone    string `json:"phone"`
	}

	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request format",
		})
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Phone = strings.TrimSpace(req.Phone)

	errors := []ValidationError{}

	if !isValidEmail(req.Email) {
		errors = append(errors, ValidationError{Field: "email", Message: "Invalid email format"})
	}

	if strength := calculatePasswordStrength(req.Password); strength < 3 {
		errors = append(errors, ValidationError{Field: "password", Message: "Password too weak"})
	}

	var existing User
	if db.Where("email = ?", req.Email).First(&existing).Error == nil {
		errors = append(errors, ValidationError{Field: "email", Message: "Email already registered"})
	}

	if len(errors) > 0 {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"errors":  errors,
		})
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	user := User{
		Email:    req.Email,
		Phone:    req.Phone,
		Password: string(hashedPassword),
	}

	if err := db.Create(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Registration failed",
		})
	}

	sess, _ := store.Get(c)
	sess.Set("user_id", user.ID)
	sess.Set("user_email", user.Email)
	sess.Save()

	return c.JSON(fiber.Map{
		"success":  true,
		"message":  "Welcome to the festival!",
		"redirect": "/dashboard",
	})
}

func handleLogout(c *fiber.Ctx) error {
	sess, _ := store.Get(c)
	sess.Destroy()
	return c.JSON(fiber.Map{
		"success":  true,
		"redirect": "/login",
	})
}

func validateEmail(c *fiber.Ctx) error {
	type Request struct {
		Email string `json:"email"`
	}

	var req Request
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(ValidationResponse{Valid: false})
	}

	email := strings.TrimSpace(strings.ToLower(req.Email))
	errors := []ValidationError{}

	if email == "" {
		errors = append(errors, ValidationError{Field: "email", Message: "Email is required"})
	} else if !isValidEmail(email) {
		errors = append(errors, ValidationError{Field: "email", Message: "Invalid email format"})
	} else {
		var existing User
		if db.Where("email = ?", email).First(&existing).Error == nil {
			errors = append(errors, ValidationError{Field: "email", Message: "Email already registered"})
		}
	}

	return c.JSON(ValidationResponse{
		Valid:  len(errors) == 0,
		Errors: errors,
	})
}

func validatePassword(c *fiber.Ctx) error {
	type Request struct {
		Password string `json:"password"`
	}

	var req Request
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(ValidationResponse{Valid: false})
	}

	errors := []ValidationError{}
	strength := calculatePasswordStrength(req.Password)

	if len(req.Password) < 8 {
		errors = append(errors, ValidationError{Field: "password", Message: "Minimum 8 characters required"})
	}

	return c.JSON(ValidationResponse{
		Valid:    len(errors) == 0 && strength >= 3,
		Errors:   errors,
		Strength: strength,
	})
}

func validatePhone(c *fiber.Ctx) error {
	type Request struct {
		Phone string `json:"phone"`
	}

	var req Request
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(ValidationResponse{Valid: false})
	}

	phone := strings.TrimSpace(req.Phone)
	errors := []ValidationError{}

	if phone != "" && !isValidPhone(phone) {
		errors = append(errors, ValidationError{Field: "phone", Message: "Invalid phone format"})
	}

	return c.JSON(ValidationResponse{
		Valid:  len(errors) == 0,
		Errors: errors,
	})
}

func isValidEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(pattern, email)
	return matched
}

func isValidPhone(phone string) bool {
	digits := regexp.MustCompile(`\d`).FindAllString(phone, -1)
	return len(digits) >= 10 && len(digits) <= 15
}

func calculatePasswordStrength(password string) int {
	strength := 0

	if len(password) >= 8 {
		strength++
	}
	if len(password) >= 12 {
		strength++
	}

	hasUpper := false
	hasLower := false
	hasDigit := false
	hasSpecial := false

	for _, c := range password {
		switch {
		case unicode.IsUpper(c):
			hasUpper = true
		case unicode.IsLower(c):
			hasLower = true
		case unicode.IsDigit(c):
			hasDigit = true
		case unicode.IsPunct(c) || unicode.IsSymbol(c):
			hasSpecial = true
		}
	}

	if hasUpper {
		strength++
	}
	if hasLower {
		strength++
	}
	if hasDigit {
		strength++
	}
	if hasSpecial {
		strength++
	}

	if strength > 5 {
		strength = 5
	}

	return strength
}
