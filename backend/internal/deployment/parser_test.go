package deployment

import "testing"

func TestParseConfigValid(t *testing.T) {
	content := []byte(`
name: ecommerce

services:
  frontend:
    context: ./frontend
    dockerfile: Dockerfile
    port: 3000
    replicas: 2

  worker:
    context: ./worker
    dockerfile: Dockerfile
    replicas: 1
`)

	cfg, err := ParseConfig(content)

	if err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}

	if cfg.Name != "ecommerce" {
		t.Errorf("unexpected application name: %s", cfg.Name)
	}

	if cfg.Services["frontend"].Port != 3000 {
		t.Errorf("unexpected frontend port")
	}
}

func TestParseConfigRejectsInvalidContext(t *testing.T) {
	content := []byte(`
name: ecommerce

services:
  backend:
    context: ../../outside
    dockerfile: Dockerfile
    port: 5000
    replicas: 1
`)

	_, err := ParseConfig(content)

	if err == nil {
		t.Fatal("expected invalid context error")
	}
}

func TestParseConfigRejectsUnknownField(t *testing.T) {
	content := []byte(`
name: ecommerce

services:
  backend:
    context: ./backend
    dockerfile: Dockerfile
    invalid_field: something
`)

	_, err := ParseConfig(content)

	if err == nil {
		t.Fatal("expected unknown field error")
	}
}

func TestParseConfigDefaultsReplicas(t *testing.T) {
	content := []byte(`
name: ecommerce

services:
  backend:
    context: ./backend
    dockerfile: Dockerfile
    port: 5000
`)

	cfg, err := ParseConfig(content)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Services["backend"].Replicas != 1 {
		t.Errorf("expected default replicas to be 1")
	}
}
