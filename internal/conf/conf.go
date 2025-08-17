package conf

type Bootstrap struct {
	Server *Server `yaml:"server"`
	Data   *Data   `yaml:"data"`
}

type Server struct {
	Http *Http `yaml:"http"`
}

type Http struct {
	Network string `yaml:"network"`
	Addr    string `yaml:"addr"`
	Timeout int64  `yaml:"timeout"`
}

type Data struct {
	Database *Database `yaml:"database"`
	Redis    *Redis    `yaml:"redis"`
}

type Database struct {
	Driver string `yaml:"driver"`
	Source string `yaml:"source"`
}

type Redis struct {
	Network      string `yaml:"network"`
	Addr         string `yaml:"addr"`
	DB           int64  `yaml:"db"`
	ReadTimeout  int64  `yaml:"read_timeout"`
	WriteTimeout int64  `yaml:"write_timeout"`
}
