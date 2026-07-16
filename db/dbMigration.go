package db
import(
	"echo-api/models"
	"log"
	
)

func MigrateDB(){
	err := DB.AutoMigrate(&models.Account{}, &models.Transaction{},&models.Customer{})
	if err != nil {
		log.Fatal("failed to migrate database",err.Error())
	}
	log.Println("database migrated successfully")

}
