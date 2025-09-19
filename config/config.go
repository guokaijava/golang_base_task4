package config

type Config struct {
	Server struct {
		Address string `mapstructure:"address"`
		Port    int    `mapstructure:"port"`
	} `mapstructure:"server"`
	Database struct {
		Dsn string `mapstructure:"dsn"`
	} `mapstructure:"database"`
}
