package config

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/dreammnck/hivemind-common/codec"
	env "github.com/caarlos0/env/v11"
)

// Config is a struct that contains all configuration for the application
// NOTE: struct name should be in lowercase and field name should be in uppercase
// you can group the configuration by adding new struct
// Example:
//
//	type Config struct {
//			...
//			GCP gcp  // no need to add tag `env` for struct here.
//	}
//
// then create gcp struct with tag `env` for each field
//
//	type gcp struct {
//		ProjectID string `env:"GCP_PROJECT_ID"`
//	}
//
// you can add field without grouping them by adding new field with tag `env`
// Example:
//
//	type Config struct {
//		...
//		AppName string `env:"APP_NAME"`
//	}
type Config struct {
	Server        Server
	AccessControl AccessControl
	Database      Database
	Firestore     Firestore
	Header        Header
	AgentEndpoint AgentEndpoint
	Gemini        Gemini
}

type Server struct {
	Hostname string `env:"HOSTNAME"`
	Port     string `env:"PORT,notEmpty"`
}

type AccessControl struct {
	AllowOrigin string `env:"ACCESS_CONTROL_ALLOW_ORIGIN"`
}

type Database struct {
	Host     string `env:"POSTGRES_HOST"`
	Port     string `env:"POSTGRES_PORT"`
	User     string `env:"POSTGRES_USER"`
	Password string `env:"POSTGRES_PASSWORD"`
	DBName   string `env:"POSTGRES_DBNAME"`
}

type Firestore struct {
	ProjectID       string        `env:"GCP_PROJECT_ID,notEmpty"`
	CredentialsJSON string        `env:"GCP_CREDENTIALS_JSON"`
	DatabaseID      string        `env:"GCP_FIRESTORE_DATABASE_ID"`
	ConnectTimeout  time.Duration `env:"GCP_FIRESTORE_CONNECT_TIMEOUT" envDefault:"30s"`
}

type AgentEndpoint struct {
	BaseURL string `env:"AGENT_WORKFLOW_BASE_URL,notEmpty"`
}

type Header struct {
	RefIDHeaderKey string `env:"REF_ID_HEADER_KEY,notEmpty"`
}

type Gemini struct {
	APIKey string `env:"GEMINI_API_KEY,notEmpty"`
	Model  string `env:"GEMINI_MODEL" envDefault:"gemini-1.5-flash"`
}

var once sync.Once
var config Config

func prefix(e string) string {
	if e == "" {
		return ""
	}

	return fmt.Sprintf("%s_", e)
}

func C(envPrefix string) Config {
	once.Do(func() {
		opts := env.Options{
			Prefix: prefix(envPrefix),
		}

		var err error
		config, err = parseEnv[Config](opts)
		if err != nil {
			log.Fatal(err)
		}

		base64Coder := codec.NewBase64Coder()
		rawCredentialsJSON, err := base64Coder.DecodeBase64(config.Firestore.CredentialsJSON)
		if err != nil {
			log.Fatal(err)
		}
		config.Firestore.CredentialsJSON = rawCredentialsJSON
	})

	return config
}

// TODO: read config from xxx.yaml file that contains ${ENV} variable e.g. serviceDLTUrl: ${SERVICE_CORE_DLT_ACCOUNT_URL}
