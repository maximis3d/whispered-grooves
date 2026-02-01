package config

type config struct {
	Env         string
	Port        string
	DatabaseUrl string
}

func Load() *config {
	return &config{
		Env:         "local",
		Port:        "8080",
		DatabaseUrl: "postgres://wg:music@localhost:5432/whispered_grooves",
	}
}
