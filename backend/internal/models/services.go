
package models

import "time"

type Service struct {
    ID             string    `json:"id"`
    ApplicationID  string    `json:"application_id"`
    Name           string    `json:"name"`
    ContextPath    string    `json:"context_path"`
    DockerfilePath string    `json:"dockerfile_path"`
    Port           *int      `json:"port"`
    Replicas       int       `json:"replicas"`
    CreatedAt      time.Time `json:"created_at"`
}
