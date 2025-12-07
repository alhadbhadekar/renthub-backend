package data

type Listing struct {
	ID          int      `json:"id"`
	Title       string   `json:"title"`
	PricePerDay int      `json:"pricePerDay"`
	Location    string   `json:"location"`
	Rating      float64  `json:"rating"`
	Images      []string `json:"images"` // <-- UPDATED
	Category    string   `json:"category"`
}

var Listings = []Listing{
	{
		ID:          1,
		Title:       "Set of 6 Wooden Chairs",
		PricePerDay: 15,
		Location:    "Philadelphia, PA",
		Rating:      4.7,
		Images: []string{
			"/chair.jpg",
			"/chair-side.jpg",
			"/chair-top.jpg",
		},
		Category: "furniture",
	},
	{
		ID:          2,
		Title:       "Modern Dining Table",
		PricePerDay: 25,
		Location:    "Philadelphia, PA",
		Rating:      4.8,
		Images: []string{
			"/table.jpg",
			"/table-closeup.jpg",
		},
		Category: "furniture",
	},
	{
		ID:          3,
		Title:       "DJ Sound System",
		PricePerDay: 80,
		Location:    "Philadelphia, PA",
		Rating:      4.9,
		Images: []string{
			"/dj.jpg",
			"/dj-setup.jpg",
			"/dj-back.jpg",
		},
		Category: "electronics",
	},
}
