package db

import (
  "gorm.io/driver/postgres"
  "gorm.io/gorm"
  "os"
  "log"
  "blog/entity"
  "gorm.io/gorm/schema"
)

func Connect() *gorm.DB {
	dsn := "host=db user=" + os.Getenv("DB_USER") + " password=" + os.Getenv("DB_PASSWORD") + " dbname=blog port=5432"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
	})
	if err != nil {
		panic(err)
	}

	err = db.AutoMigrate(&entity.Blog{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	return db
}
