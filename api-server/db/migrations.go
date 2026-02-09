package db

func MigrateDB() error {
	return DB.AutoMigrate(&Job{}, &Visit{}, &Image{})
}
