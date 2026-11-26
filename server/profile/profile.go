package profile

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
)

type Profile struct {
	Driver      string `json:"driver"`
	DSN         string `json:"dsn"`
	Addr        string `json:"addr"`
	Port        int    `json:"port"`
	Mode        string `json:"mode"`
	JWTSecret   string `json:"jwt_secret"`
	Data        string `json:"data"`
	FrontendDir string `json:"frontend_dir"`
}

// Load applies defaults < explicit JSON file < BOILERPLATE_* environment.
func Load(file string) (*Profile, error) {
	p := &Profile{Driver: "sqlite", DSN: "data/boilerplate.sqlite", Addr: "127.0.0.1", Port: 8080, Mode: "dev", Data: "data/files", FrontendDir: "web/dist"}
	if file != "" {
		f, err := os.Open(file)
		if err != nil {
			return nil, errors.New("cannot open configuration file")
		}
		defer f.Close()
		dec := json.NewDecoder(f)
		dec.DisallowUnknownFields()
		if err := dec.Decode(p); err != nil {
			return nil, errors.New("invalid configuration JSON")
		}
	}
	for key, dst := range map[string]*string{"DRIVER": &p.Driver, "DSN": &p.DSN, "ADDR": &p.Addr, "MODE": &p.Mode, "JWT_SECRET": &p.JWTSecret, "DATA": &p.Data, "FRONTEND_DIR": &p.FrontendDir} {
		if v, ok := os.LookupEnv("BOILERPLATE_" + key); ok {
			*dst = v
		}
	}
	if v, ok := os.LookupEnv("BOILERPLATE_PORT"); ok {
		var err error
		p.Port, err = strconv.Atoi(v)
		if err != nil {
			return nil, errors.New("invalid port")
		}
	}
	if p.Driver != "sqlite" && p.Driver != "mysql" && p.Driver != "postgres" {
		return nil, errors.New("driver must be sqlite, mysql or postgres")
	}
	if p.DSN == "" {
		return nil, errors.New("DSN is required")
	}
	if p.Port < 1 || p.Port > 65534 {
		return nil, errors.New("port must leave room for gRPC on port+1")
	}
	if p.Mode != "dev" && p.Mode != "prod" {
		return nil, errors.New("mode must be dev or prod")
	}
	if p.Data == "" {
		return nil, errors.New("data directory is required")
	}
	return p, nil
}
func (p *Profile) ValidateServer() error {
	if len(p.JWTSecret) < 32 || p.JWTSecret == "CHANGE_ME_TO_A_RANDOM_SECRET_AT_LEAST_32_BYTES" {
		return fmt.Errorf("set BOILERPLATE_JWT_SECRET to a random secret of at least 32 bytes")
	}
	return nil
}
