package config

type (
	AppConfig struct {
		Name string
	}

	HttpAppConfig struct {
		Host      string
		Port      int
		PublicURL string `mapstructure:"public_url"`
		Debug     bool
		Flaggo    bool
	}

	DatabaseConfig struct {
		Driver             string
		DSN                string
		Replicas           []string
		MaxIdleConnections int `mapstructure:"max_idle_connections"`
		MaxOpenConnections int `mapstructure:"max_open_connections"`
		Host               string
		Username           string
		Password           string
		DatabaseName       string `mapstructure:"database_name"`
		Port               int64
		SQLitePath         string `mapstructure:"sqlite_path"`
	}

	StorageConfig struct {
		Endpoint        string `mapstructure:"endpoint"`
		AccessKey       string `mapstructure:"access_key"`
		SecretAccessKey string `mapstructure:"secret_access_key"`
		UseSSL          bool   `mapstructure:"use_ssl"`
		Bucket          string `mapstructure:"bucket"`
		Region          string `mapstructure:"region"`
	}

	WorkerAppConfig struct {
		Provider string           `mapstructure:"provider"`
		NATS     NATSWorkerConfig `mapstructure:"nats"`
	}

	NATSWorkerConfig struct {
		URL      string                   `mapstructure:"url"`
		Embedded NATSEmbeddedServerConfig `mapstructure:"embedded"`
	}

	NATSEmbeddedServerConfig struct {
		Enable   bool   `mapstructure:"enable"`
		Host     string `mapstructure:"host"`
		Port     int    `mapstructure:"port"`
		StoreDir string `mapstructure:"store_dir"`
	}

	LogConfig struct {
		File struct {
			Enable   bool   `mapstructure:"enable"`
			StdOut   string `mapstructure:"stdout"`
			Rotation bool   `mapstructure:"rotation"`
		}
	}

	EncryptionConfig struct {
		DatabaseIVKey string `mapstructure:"database_iv_key"`
	}

	FlaggoConfig struct {
		Provider string `mapstructure:"provider"`
		Redis    struct {
			Connection string `mapstructure:"connection"`
			Prefix     string `mapstructure:"prefix"`
			Database   int    `mapstructure:"database"`
		} `mapstructure:"redis"`
		File struct {
			Path string `mapstructure:"path"`
		} `mapstructure:"file"`
		Auth struct {
			Enabled  bool   `mapstructure:"enabled"`
			Username string `mapstructure:"username"`
			Password string `mapstructure:"password"`
		}
	}

	RedisConfig struct {
		Connection string `mapstructure:"connection"`
		Timeout    int    `mapstructure:"timeout"`
		MaxIdle    int    `mapstructure:"max_idle"`
		MaxActive  int    `mapstructure:"max_active"`
		Prefix     string `mapstructure:"prefix"`
	}

	JWTConfig struct {
		SecretKey           string `mapstrcuture:"secret_key"`
		RefreshSecretKey    string `mapstructure:"refresh_secret_key"`
		ExpirationInSeconds int64  `mapstructure:"expiration_in_seconds"`
	}

	OAuthConfig struct {
		// DashboardURL is where the OAuth callback redirects to after a successful connection.
		DashboardURL string `mapstructure:"dashboard_url"`
	}

	Config struct {
		App        AppConfig        `mapstructure:"app"`
		Database   DatabaseConfig   `mapstructure:"database"`
		Log        LogConfig        `mapstructure:"log"`
		Redis      RedisConfig      `mapstructure:"redis"`
		Storage    StorageConfig    `mapstructure:"storage"`
		JWT        JWTConfig        `mapstructure:"jwt"`
		Encryption EncryptionConfig `mapstructure:"encryption"`
		OAuth      OAuthConfig      `mapstructure:"oauth"`
		Flaggo     FlaggoConfig     `mapstructure:"flaggo"`
		HttpApp    HttpAppConfig    `mapstructure:"http_app"`
		WorkerApp  WorkerAppConfig  `mapstructure:"worker_app"`
	}
)
