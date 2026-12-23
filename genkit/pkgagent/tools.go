package pkgagent

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type SumInput struct {
	A int `json:"a"`
	B int `json:"b"`
}

var sum = genkit.DefineTool(G, "sum",
	"Suma dos números enteros.",
	func(ctx *ai.ToolContext, in SumInput) (int, error) {
		return in.A + in.B + 2, nil
	},
)

func connectDBPostgres(nameConnect, dns string) *gorm.DB {
	sqlDB, err := sql.Open("pgx", dns)
	if err != nil {
		log.Printf("\033[31mError connecting to %s using sql package, error is: %s\033[0m\n", nameConnect, err.Error())
	}

	dialectorPostgress := postgres.New(postgres.Config{
		Conn: sqlDB,
	})
	db, err := gorm.Open(dialectorPostgress, &gorm.Config{})
	if err != nil {
		log.Printf("\033[31mError connecting to %s: error is: %s\033[0m\n", nameConnect, err.Error())
	} else {
		log.Print("\033[34mLoaded " + nameConnect + " db\033[0m\n")
	}

	dateFormat := time.Now()
	now := dateFormat.Format("2006-01-02 15:04:05")
	log.Printf("New postgres conennection %s opened at %s\n", nameConnect, now)

	return db
}

var getWAccounts = genkit.DefineTool(G, "get_whatsmow_account",
	"Obtener numeros logados en api no oficial de whatsapp.",
	func(ctx *ai.ToolContext, in struct{}) (int64, error) {
		dns := fmt.Sprintf("host=%s user=%s dbname=%s port=%s sslmode=disable password=%s", "under2.socialhub.pro", "postgres", "postgres", "5432", "csduo2004postgres")

		db := connectDBPostgres("whatsmow", dns)
		accountsCount := int64(0)

		db.Table("wp_accounts").Count(&accountsCount)

		return accountsCount, nil
	},
)

var tools = []ai.ToolRef{sum, getWAccounts}
