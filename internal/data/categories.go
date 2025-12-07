package data

type Category struct {
	ID          int    `json:"id"`
	Key         string `json:"key"`
	Label       string `json:"label"`
	Icon        string `json:"icon"`
	HeroImage   string `json:"heroImage"`
	Description string `json:"description"`
}

var Categories = []Category{
	{
		ID:          1,
		Key:         "furniture",
		Label:       "Furniture",
		Icon:        "🪑",
		HeroImage:   "https://images.unsplash.com/photo-1505691723518-36a5ac3be353?auto=format&fit=crop&w=1600&q=80",
		Description: "Rent tables, chairs, sofas, and more.",
	},
	{
		ID:          2,
		Key:         "electronics",
		Label:       "Electronics",
		Icon:        "📷",
		HeroImage:   "https://images.unsplash.com/photo-1510557880182-3d4d3cba35a5?auto=format&fit=crop&w=1600&q=80",
		Description: "Cameras, projectors, speakers, consoles.",
	},
	{
		ID:          3,
		Key:         "party",
		Label:       "Party Supplies",
		Icon:        "🎉",
		HeroImage:   "https://images.unsplash.com/photo-1504196606672-aef5c9cefc92?auto=format&fit=crop&w=1600&q=80",
		Description: "Tents, lights, décor, sound systems.",
	},
	{
		ID:          4,
		Key:         "outdoor",
		Label:       "Outdoor",
		Icon:        "🏕️",
		HeroImage:   "https://images.unsplash.com/photo-1500530855697-b586d89ba3ee?auto=format&fit=crop&w=1600&q=80",
		Description: "Camping & sports gear.",
	},
	{
		ID:          5,
		Key:         "vehicles",
		Label:       "Vehicles",
		Icon:        "🚲",
		HeroImage:   "https://images.unsplash.com/photo-1511300636408-a63a89df3482?auto=format&fit=crop&w=1600&q=80",
		Description: "Bikes, scooters, trailers.",
	},
	{
		ID:          6,
		Key:         "tools",
		Label:       "Tools",
		Icon:        "🛠️",
		HeroImage:   "https://images.unsplash.com/photo-1517248135467-4c7edcad34c4?auto=format&fit=crop&w=1600&q=80",
		Description: "DIY equipment & power tools.",
	},
}
