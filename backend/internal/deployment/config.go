
package deployment

type ApplicationConfig struct {
	Name     string                   `yaml:"name"`
	Services map[string]ServiceConfig `yaml:"services"`
}

type ServiceConfig struct {
	Context    string `yaml:"context"`
	Dockerfile string `yaml:"dockerfile"`
	Port       int    `yaml:"port"`
	Replicas   int    `yaml:"replicas"`
}
