package gorm

import (
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewGormDB(dns string) *gorm.DB {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	db, err := gorm.Open(postgres.Open(dns), &gorm.Config{Logger: logger.Default.LogMode(logger.Info)})
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	return db
}
