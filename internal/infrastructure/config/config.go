package config

import (
	"codebase-app/pkg/config"
	"sync"

	"github.com/rs/zerolog/log"
)

var (
	Envs *Config // Envs is global vars Config.
	once sync.Once
)

type Config struct {
	App struct {
		Environtment string `env:"APP_ENV" env-default:"production"`
		Port         string `env:"APP_PORT" env-default:"3000"`
		WSPort       string `env:"WS_PORT"`
		LogLevel     string `env:"APP_LOG_LEVEL" env-default:"debug"`
	}
	DB struct {
		ConnectionTimeout int `env:"DB_CONN_TIMEOUT" env-default:"30" env-description:"database timeout in seconds"`
		MaxOpenCons       int `env:"DB_MAX_OPEN_CONS" env-default:"20" env-description:"database max open conn in seconds"`
		MaxIdleCons       int `env:"DB_MAX_IdLE_CONS" env-default:"20" env-description:"database max idle conn in seconds"`
		ConnMaxLifetime   int `env:"DB_CONN_MAX_LIFETIME" env-default:"0" env-description:"database conn max lifetime in seconds"`
	}
	Guard struct {
		JwtPrivateKey   string `env:"JWT_PRIVATE_KEY"`
		JwtPrivateKeyWs string `env:"JWT_PRIVATE_KEY_WS"`
		JwtWsExp        int    `env:"JWT_WS_EXP" env-default:"60"` // in seconds
	}
	DigihubFirebase struct {
		FilePath string `env:"DIGIHUB_FIREBASE_FILE_PATH" env-default:"./serviceAccountKey.json"`
	}
	FrontendURL struct {
		ClientBaseURL     string `env:"FRONTEND_CLIENT_BASE_URL" env-default:"http://localhost:5000"`
		AdminBaseURL      string `env:"FRONTEND_ADMIN_BASE_URL" env-default:"http://localhost:6000"`
		CommercialBaseURL string `env:"FRONTEND_COMMERCIAL_BASE_URL" env-default:"http://localhost:7000"`
		BusinessBaseURL   string `env:"FRONTEND_BUSINESS_BASE_URL" env-default:"http://localhost:7000"`

		EmailVerification string `env:"FRONTEND_EMAIL_VERIFICATION_URL" env-default:"/auth/email-verification"`
		PasswordReset     string `env:"FRONTEND_PASSWORD_RESET_URL" env-default:"/auth/reset-password"`

		CrownerEventDetail     string `env:"FRONTEND_CROWNER_EVENT_DETAIL_URL" env-default:"/user/crowner/events/"`
		CrownerCommunityDetail string `env:"FRONTEND_CROWNER_COMMUNITY_DETAIL_URL" env-default:"/user/crowner/communities/"`
		CrownerTutorDetail     string `env:"FRONTEND_CROWNER_TUTOR_DETAIL_URL" env-default:"/user/crowner/community-tutors/"`

		AdminCrownerEventDetail     string `env:"FRONTEND_ADMIN_CROWNER_EVENT_DETAIL_URL" env-default:"/crowner/events/"`
		AdminCrownerCommunityDetail string `env:"FRONTEND_ADMIN_CROWNER_COMMUNITY_DETAIL_URL" env-default:"/crowner/communities/"`
		AdminCrownerTutorDetail     string `env:"FRONTEND_ADMIN_CROWNER_TUTOR_DETAIL_URL" env-default:"/crowner/community-tutors/"`
		AdminDiscussionDetail       string `env:"FRONTEND_ADMIN_DISCUSSION_DETAIL_URL" env-default:"/discussions/"`

		CommercialListingDetail string `env:"FRONTEND_COMMERCIAL_LISTING_DETAIL_URL" env-default:"/listing/"`
		BusinessListingDetail   string `env:"FRONTEND_BUSINESS_LISTING_DETAIL_URL" env-default:"/user/listing/"`
	}
	CrownersPostgres struct {
		Host     string `env:"CROWNERS_POSTGRES_HOST" env-default:"localhost"`
		Port     string `env:"CROWNERS_POSTGRES_PORT" env-default:"5432"`
		Username string `env:"CROWNERS_POSTGRES_USER" env-default:"postgres"`
		Password string `env:"CROWNERS_POSTGRES_PASSWORD" env-default:"postgres"`
		Database string `env:"CROWNERS_POSTGRES_DB" env-default:"venatronics"`
		SslMode  string `env:"CROWNERS_POSTGRES_SSL_MODE" env-default:"disable"`
	}
	Mail struct {
		Host     string `env:"MAIL_SMTP_HOST" env-default:"smtp.gmail.com"`
		Port     int    `env:"MAIL_SMTP_PORT" env-default:"587"`
		Username string `env:"MAIL_SMTP_USERNAME"`
		Password string `env:"MAIL_SMTP_PASSWORD"`
	}
	AdminEmail struct {
		Address string `env:"ADMIN_EMAIL_ADDRESS" env-default:"irham.sahbana@venatronics.com"`
	}
	EmailVerificationQueueNats struct {
		NatsURL string `env:"NATS_URL" env-default:"nats://localhost:4222"`
	}
	CrownersStorage struct {
		Key      string `env:"CROWNERS_STORAGE_KEY"`
		Secret   string `env:"CROWNERS_STORAGE_SECRET"`
		Endpoint string `env:"CROWNERS_STORAGE_ENDPOINT"`
		Region   string `env:"CROWNERS_STORAGE_REGION"`
		Bucket   string `env:"CROWNERS_STORAGE_BUCKET"`
	}
	Oauth struct {
		Google struct {
			ClientId     string `env:"GOOGLE_CLIENT_ID"`
			ClientSecret string `env:"GOOGLE_CLIENT_SECRET"`
			RedirectURL  string `env:"GOOGLE_REDIRECT_URL"`
		}
	}
	VenamonGolog struct {
		Token    string `env:"VENAMON_GOLOG_TOKEN" env-default:"6418397550:AAEUTeuJUwBcR1j0fUNRGwzztfSyuuzmLKI"`
		ChatId   int64  `env:"VENAMON_GOLOG_CHAT_ID" env-default:"-1002247847967"`
		ThreadId int    `env:"VENAMON_GOLOG_THREAD_ID" env-default:"274"`
	}
	Typesense struct {
		Server string `env:"TYPESENSE_SERVER" env-default:"http://localhost:8108"`
		APIKey string `env:"TYPESENSE_API_KEY" env-default:"xyz"`
	}
	Stripe struct {
		SecretKey     string `env:"STRIPE_SECRET_KEY"`
		WebhookSecret string `env:"STRIPE_WEBHOOK_SECRET"`
		SuccessURL    string `env:"STRIPE_SUCCESS_URL"`
		CancelURL     string `env:"STRIPE_CANCEL_URL"`
	}
	Twilio struct {
		ServiceId        string `env:"TWILIO_SERVICE_ID"`
		AccountSID       string `env:"TWILIO_ACCOUNT_SID"`
		AuthToken        string `env:"TWILIO_AUTH_TOKEN"`
		CountryConstaint string `env:"TWILIO_COUNTRY_CONSTRAINT" env-default:"CANADA"`
	}
	Service struct {
		SafeGuard struct {
			BaseURL          string `env:"SERVICE_SAFEGUARD_BASE_URL"`
			PredictText      string `env:"SERVICE_SAFEGUARD_PREDICT_TEXT" env-default:"/predict_text/"`
			PredictTextFile  string `env:"SERVICE_SAFEGUARD_PREDICT_TEXT_FILE" env-default:"/predict_file/"`
			PredictImageFile string `env:"SERVICE_SAFEGUARD_PREDICT_IMAGE_FILE" env-default:"/predict_image_file/"`
			Token            string `env:"SERVICE_SAFEGUARD_TOKEN"`
			IsEnable         bool   `env:"SERVICE_SAFEGUARD_ENABLED" env-default:"false"`
		}
		MixBread struct {
			BaseURL  string `env:"SERVICE_MIXBREAD_BASE_URL" env-default:"https://api.mixedbread.ai/v1/embeddings/"`
			Token    string `env:"SERVICE_MIXBREAD_TOKEN"`
			IsEnable bool   `env:"SERVICE_MIXBREAD_ENABLED" env-default:"false"`
		}
		OpenAIModeration struct {
			BaseURL  string `env:"SERVICE_OPENAI_MODERATION_BASE_URL" env-default:"https://api.openai.com/v1/moderations"`
			APIKey   string `env:"SERVICE_OPENAI_MODERATION_API_KEY"`
			IsEnable bool   `env:"SERVICE_OPENAI_MODERATION_ENABLED" env-default:"false"`
		}
	}
	CronSchedule struct {
		ForListingReminder string `env:"CRON_SCHEDULE_FOR_LISTING_REMINDER" env-default:"0 * * * *"`
	}
	IsEnable struct {
	}
}

// Option is Configure type return func.
type Option = func(c *Configure) error

// Configure is the data struct.
type Configure struct {
	path     string
	filename string
}

// Configuration create instance.
func Configuration(opts ...Option) *Configure {
	c := &Configure{}

	for _, opt := range opts {
		err := opt(c)
		if err != nil {
			panic(err)
		}
	}
	return c
}

// Initialize will create instance of Configure.
func (c *Configure) Initialize() {
	once.Do(func() {
		Envs = &Config{}
		if err := config.Load(config.Opts{
			Config:    Envs,
			Paths:     []string{c.path},
			Filenames: []string{c.filename},
		}); err != nil {
			log.Fatal().Err(err).Msg("get config error")
		}
	})
}

// WithPath will assign to field path Configure.
func WithPath(path string) Option {
	return func(c *Configure) error {
		c.path = path
		return nil
	}
}

// WithFilename will assign to field name Configure.
func WithFilename(name string) Option {
	return func(c *Configure) error {
		c.filename = name
		return nil
	}
}
