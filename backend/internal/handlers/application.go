package handlers

import (
    "net/http"
    "regexp"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5/pgxpool"
)

type ApplicationHandler struct {
    DB *pgxpool.Pool
}

func NewApplicationHandler(db *pgxpool.Pool) *ApplicationHandler {
    return &ApplicationHandler{
        DB: db,
    }
}

type CreateApplicationRequest struct {
    Name          string `json:"name" binding:"required"`
    RepositoryURL string `json:"repository_url" binding:"required,url"`
    Branch        string `json:"branch"`
}

func generateNamespace(name, userID string) string {

    name = strings.ToLower(name)

    re := regexp.MustCompile(`[^a-z0-9-]+`)
    name = re.ReplaceAllString(name, "-")
    name = strings.Trim(name, "-")

    if len(name) > 30 {
        name = name[:30]
    }

    suffix := strings.ReplaceAll(userID, "-", "")

    if len(suffix) > 8 {
        suffix = suffix[:8]
    }

    return "cd-" + name + "-" + suffix
}

func (h *ApplicationHandler) CreateApplication(c *gin.Context) {

    userID := c.GetString("user_id")

    var req CreateApplicationRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid application details",
        })
        return
    }

    name := strings.TrimSpace(req.Name)

    if len(name) == 0 || len(name) > 100 {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Application name must be between 1 and 100 characters",
        })
        return
    }

    branch := strings.TrimSpace(req.Branch)

    if branch == "" {
        branch = "main"
    }

    namespace := generateNamespace(name, userID)

    var app struct {
        ID            string `json:"id"`
        Name          string `json:"name"`
        RepositoryURL string `json:"repository_url"`
        Branch        string `json:"branch"`
        Namespace     string `json:"namespace"`
    }

    err := h.DB.QueryRow(
        c.Request.Context(),
        `
        INSERT INTO applications
        (user_id, name, repository_url, branch, namespace)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id, name, repository_url, branch, namespace
        `,
        userID,
        name,
        req.RepositoryURL,
        branch,
        namespace,
    ).Scan(
        &app.ID,
        &app.Name,
        &app.RepositoryURL,
        &app.Branch,
        &app.Namespace,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Could not create application",
        })
        return
    }

    c.JSON(http.StatusCreated, gin.H{
        "message":     "Application created successfully",
        "application": app,
    })
}

func (h *ApplicationHandler) GetApplications(c *gin.Context) {

    userID := c.GetString("user_id")

    rows, err := h.DB.Query(
        c.Request.Context(),
        `
        SELECT id, name, repository_url, branch, namespace, created_at
        FROM applications
        WHERE user_id = $1
        ORDER BY created_at DESC
        `,
        userID,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Could not fetch applications",
        })
        return
    }

    defer rows.Close()

    applications := make([]map[string]interface{}, 0)

    for rows.Next() {

        var id, name, repositoryURL, branch, namespace string
        var createdAt interface{}

        err := rows.Scan(
            &id,
            &name,
            &repositoryURL,
            &branch,
            &namespace,
            &createdAt,
        )

        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{
                "error": "Could not read applications",
            })
            return
        }

        applications = append(applications, map[string]interface{}{
            "id":             id,
            "name":           name,
            "repository_url": repositoryURL,
            "branch":         branch,
            "namespace":      namespace,
            "created_at":     createdAt,
        })
    }

    if err := rows.Err(); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Could not read applications",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "applications": applications,
    })
}

func (h *ApplicationHandler) GetApplication(c *gin.Context) {

    userID := c.GetString("user_id")
    appID := c.Param("id")

    var app struct {
        ID            string `json:"id"`
        Name          string `json:"name"`
        RepositoryURL string `json:"repository_url"`
        Branch        string `json:"branch"`
        Namespace     string `json:"namespace"`
    }

    err := h.DB.QueryRow(
        c.Request.Context(),
        `
        SELECT id, name, repository_url, branch, namespace
        FROM applications
        WHERE id = $1 AND user_id = $2
        `,
        appID,
        userID,
    ).Scan(
        &app.ID,
        &app.Name,
        &app.RepositoryURL,
        &app.Branch,
        &app.Namespace,
    )

    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "error": "Application not found",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "application": app,
    })
}

func (h *ApplicationHandler) DeleteApplication(c *gin.Context) {

    userID := c.GetString("user_id")
    appID := c.Param("id")

    result, err := h.DB.Exec(
        c.Request.Context(),
        `
        DELETE FROM applications
        WHERE id = $1 AND user_id = $2
        `,
        appID,
        userID,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Could not delete application",
        })
        return
    }

    if result.RowsAffected() == 0 {
        c.JSON(http.StatusNotFound, gin.H{
            "error": "Application not found",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Application deleted successfully",
    })
}