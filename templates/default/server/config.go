package server

// PublicConfig contains only settings safe to expose before sign-in.
type PublicConfig struct {
	Name     string `koanf:"app_name"`
	Logo     string `koanf:"app_logo"`
	DemoMode bool   `koanf:"demo_mode"`
}
