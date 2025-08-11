package operations

import "higher-lower/database"

// eğer compare true ise A2 -> A1 ve A2 = database.Select() yapılır

func Update(a1 *database.Artist, a2 *database.Artist) {
	*a1 = *a2
	*a2 = database.Select()
}
