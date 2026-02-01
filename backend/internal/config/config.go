package config

type config struct {
	Env  string
	Port string
}

func Load() *config {
	return &config{
		Env:  "local",
		Port: "8080",
	}
}
