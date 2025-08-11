package database

import (
	"log"
	"math/rand"
	"time"
)

type Artist struct {
	Name      string
	Listeners int
	Picture   string
}

var Singers []Artist

func Init() {
	rand.Seed(time.Now().UnixNano())
	Singers = transfer()
	log.Printf("Added %d singers", len(Singers))
}

func transfer() []Artist { // Veritabanından verileri çekip Artist nesnesi tutan bir dilime koyar.
	rows, err := DB.Query(`SELECT Name, "Monthly Listeners", Photo FROM artists`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		var listeners int
		var picture string
		err := rows.Scan(&name, &listeners, &picture)
		if err != nil {
			log.Fatal(err)
		}
		newArtist := Artist{Name: name, Listeners: listeners, Picture: picture}
		Singers = append(Singers, newArtist)
	}

	return Singers
}
