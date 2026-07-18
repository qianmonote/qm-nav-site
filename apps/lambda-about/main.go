package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Request struct {
	Path string `json:"path"`
}

type Profile struct {
	AvatarURL string   `json:"avatarUrl"`
	Bio       string   `json:"bio"`
	Email     string   `json:"email"`
	GitHub    string   `json:"github"`
	Location  string   `json:"location"`
	Name      string   `json:"name"`
	Skills    []string `json:"skills"`
	Username  string   `json:"username"`
}

type rdsSecret struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Host     string `json:"host"`
	Port     json.RawMessage `json:"port"`
	Dbname   string `json:"dbname"`
}

func (s rdsSecret) port() int {
	if len(s.Port) == 0 {
		return 5432
	}
	// port may be a number or a quoted string
	var n int
	if err := json.Unmarshal(s.Port, &n); err == nil && n > 0 {
		return n
	}
	var str string
	if err := json.Unmarshal(s.Port, &str); err == nil {
		var n2 int
		if _, err := fmt.Sscanf(str, "%d", &n2); err == nil && n2 > 0 {
			return n2
		}
	}
	return 5432
}

var pool *pgxpool.Pool

func init() {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	log.Println("init: loading AWS config")
	dsn, err := buildDSN(ctx)
	if err != nil {
		log.Fatalf("init: build DSN failed: %v", err)
	}

	log.Println("init: creating connection pool")
	pool, err = pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("init: create pool failed: %v", err)
	}

	log.Println("init: pinging database")
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("init: ping failed: %v", err)
	}
	log.Println("init: ready")
}

func buildDSN(ctx context.Context) (string, error) {
	secretArn := os.Getenv("DB_SECRET_ARN")
	if secretArn == "" {
		return "", fmt.Errorf("DB_SECRET_ARN is not set")
	}
	log.Printf("init: fetching secret %s", secretArn)

	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion("us-east-1"),
	)
	if err != nil {
		return "", fmt.Errorf("load aws config: %w", err)
	}

	log.Println("init: calling GetSecretValue")
	sm := secretsmanager.NewFromConfig(cfg)
	out, err := sm.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretArn),
	})
	if err != nil {
		return "", fmt.Errorf("get secret value: %w", err)
	}
	log.Println("init: secret retrieved")

	var s rdsSecret
	if err := json.Unmarshal([]byte(*out.SecretString), &s); err != nil {
		return "", fmt.Errorf("parse secret json: %w", err)
	}

	dbName := s.Dbname
	if dbName == "" {
		dbName = "postgres"
	}
	host := os.Getenv("DB_HOST")
	if host == "" {
		host = s.Host
	}
	port := s.port()
	log.Printf("init: connecting to %s:%d/%s as %s", host, port, dbName, s.Username)

	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=require",
		host, port, s.Username, s.Password, dbName), nil
}

func handler(ctx context.Context, _ Request) (Profile, error) {
	var p Profile
	err := pool.QueryRow(ctx,
		`SELECT username, name, bio, location, skills, github, email, "avatarUrl" FROM profile LIMIT 1`,
	).Scan(&p.Username, &p.Name, &p.Bio, &p.Location, &p.Skills, &p.GitHub, &p.Email, &p.AvatarURL)
	if err != nil {
		return Profile{}, fmt.Errorf("query profile: %w", err)
	}
	return p, nil
}

func main() {
	lambda.Start(handler)
}
