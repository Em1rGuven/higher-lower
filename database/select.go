package database

import (
	"log"
	"math/rand"
	"sync"
)

var mu sync.Mutex

func Select() Artist { // Singers içinden 1 kişi seçip döndürür. O kişiyi listeden çıkarır.
	mu.Lock()
	defer mu.Unlock()
	if len(Singers) == 0 {
		log.Fatal("No singers found")
	}

	i := rand.Intn(len(Singers))

	singer := Singers[i]
	cut(i)
	return singer
}

func cut(i int) {
	if i < 0 || i >= len(Singers) {
		return
	}
	Singers = append(Singers[:i], Singers[i+1:]...)
}
