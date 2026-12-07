package handlers

import (
    "errors"
    "net/http"
    "strings"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
    "golang.org/x/crypto/bcrypt"

    "clouddeploy/internal/config"
    "clouddeploy/internal/models"
)

type AuthHandler struct {
	DB  *pgxpool.Pool
	CFG *config.Config
}

func NewAuthHandler(
	db *pgxpool.Pool,
	cfg *config.Config,
) *AuthHandler {
	return &AuthHandler{
		DB:  db,
		CFG: cfg,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid registration details",
		})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not process password",
		})
		return
	}

	var user models.User

	err = h.DB.QueryRow(
		c.Request.Context(),
		`
		INSERT INTO users (email, password_hash)
		VALUES ($1, $2)
		RETURNING id, email, created_at
		`,
		email,
		string(hashedPassword),
	).Scan(
		&user.ID,
		&user.Email,
		&user.CreatedAt,
	)

	if err != nil {

		c.JSON(http.StatusConflict, gin.H{
			"error": "Email may already be registered",
		})

		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Registration successful",
		"user":    user,
	})
}

func (h *AuthHandler) Login(c *gin.Context) {

    var req models.LoginRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid login details",
        })
        return
    }

    email := strings.ToLower(strings.TrimSpace(req.Email))

    var user models.User
    var passwordHash string

    err := h.DB.QueryRow(
        c.Request.Context(),
        `
        SELECT id, email, password_hash, created_at
        FROM users
        WHERE email = $1
        `,
        email,
    ).Scan(
        &user.ID,
        &user.Email,
        &passwordHash,
        &user.CreatedAt,
    )

    if errors.Is(err, pgx.ErrNoRows) {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "Invalid email or password",
        })
        return
    }

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Something went wrong",
        })
        return
    }

    err = bcrypt.CompareHashAndPassword(
        []byte(passwordHash),
        []byte(req.Password),
    )

    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "Invalid email or password",
        })
        return
    }

    token := jwt.NewWithClaims(
        jwt.SigningMethodHS256,
        jwt.RegisteredClaims{
            Subject:   user.ID,
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
        },
    )

    signedToken, err := token.SignedString(
        []byte(h.CFG.JWTSecret),
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Could not generate authentication token",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Login successful",
        "token":   signedToken,
        "user":    user,
    })
}
