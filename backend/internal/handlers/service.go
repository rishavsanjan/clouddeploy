package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"clouddeploy/internal/models"
)

type ServiceHandler struct {
	DB *pgxpool.Pool
}

func NewServiceHandler(
	db *pgxpool.Pool,
) *ServiceHandler {
	return &ServiceHandler{
		DB: db,
	}
}

func (h *ServiceHandler) GetServices(c *gin.Context) {
	ctx := c.Request.Context()

	userID := c.GetString("user_id")
	appID := c.Param("id")

	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	// First verify that the application belongs to this user.
	var exists bool

	err := h.DB.QueryRow(ctx, `
        SELECT EXISTS (
            SELECT 1
            FROM applications
            WHERE id = $1 AND user_id = $2
        )
    `, appID, userID).Scan(&exists)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not verify application",
		})
		return
	}

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "application not found",
		})
		return
	}

	rows, err := h.DB.Query(ctx, `
        SELECT
            id,
            application_id,
            name,
            context_path,
            dockerfile_path,
            port,
            replicas,
            created_at
        FROM services
        WHERE application_id = $1
        ORDER BY name
    `, appID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not fetch services",
		})
		return
	}

	defer rows.Close()

	services := make([]models.Service, 0)

	for rows.Next() {
		var service models.Service

		err := rows.Scan(
			&service.ID,
			&service.ApplicationID,
			&service.Name,
			&service.ContextPath,
			&service.DockerfilePath,
			&service.Port,
			&service.Replicas,
			&service.CreatedAt,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "could not read service",
			})
			return
		}

		services = append(services, service)
	}

	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not read services",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"services": services,
		"count":    len(services),
	})
}
