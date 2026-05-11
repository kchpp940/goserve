package mongo

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/afteracademy/goserve/v2/config"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type DbConfig struct {
	User        string
	Pwd         string
	Host        string
	Port        uint16
	Name        string
	MinPoolSize uint16
	MaxPoolSize uint16
	Timeout     time.Duration
}

func LoadConfig() (*DbConfig, error) {
	oldCfg, err := config.LoadMongoConfig()
	if err != nil {
		return nil, err
	}
	return &DbConfig{
		User:        oldCfg.User,
		Pwd:         oldCfg.Pwd,
		Host:        oldCfg.Host,
		Port:        oldCfg.Port,
		Name:        oldCfg.Name,
		MinPoolSize: oldCfg.MinPoolSize,
		MaxPoolSize: oldCfg.MaxPoolSize,
		Timeout:     oldCfg.Timeout,
	}, nil
}

func MustLoadConfig() *DbConfig {
	cfg, err := LoadConfig()
	if err != nil {
		panic(err)
	}
	return cfg
}

func DefaultConfig() *DbConfig {
	return MustLoadConfig()
}

func NewDatabaseFromEnv(ctx context.Context) (Database, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return nil, err
	}
	return NewDatabase(ctx, *cfg), nil
}

func MustNewDatabaseFromEnv(ctx context.Context) Database {
	db, err := NewDatabaseFromEnv(ctx)
	if err != nil {
		panic(err)
	}
	return db
}

type Document[T any] interface {
	EnsureIndexes(Database)
}

type Database interface {
	GetInstance() *database
	Connect()
	Disconnect()
}

type database struct {
	*mongo.Database
	context context.Context
	config  DbConfig
}

func NewDatabase(ctx context.Context, config DbConfig) Database {
	db := database{
		context: ctx,
		config:  config,
	}
	return &db
}

func (db *database) GetInstance() *database {
	return db
}

func (db *database) Connect() {
	uri := fmt.Sprintf(
		"mongodb://%s:%s@%s:%d/%s",
		db.config.User, db.config.Pwd, db.config.Host, db.config.Port, db.config.Name,
	)

	clientOptions := options.Client().ApplyURI(uri)
	clientOptions.SetMaxPoolSize(uint64(db.config.MaxPoolSize))
	clientOptions.SetMaxPoolSize(uint64(db.config.MinPoolSize))

	fmt.Println("connecting mongo...")
	client, err := mongo.Connect(db.context, clientOptions)
	if err != nil {
		log.Fatal("connection to mongo failed!: ", err)
	}

	err = client.Ping(db.context, nil)
	if err != nil {
		log.Panic("pinging to mongo failed!: ", err)
	}
	fmt.Println("connected to mongo!")

	db.Database = client.Database(db.config.Name)
}

func (db *database) Disconnect() {
	fmt.Println("disconnecting mongo...")
	err := db.Client().Disconnect(db.context)
	if err != nil {
		log.Panic(err)
	}
	fmt.Println("disconnected mongo")
}

func NewObjectID(id string) (primitive.ObjectID, error) {
	i, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		err = errors.New(id + " is not a valid mongo id")
	}
	return i, err
}
