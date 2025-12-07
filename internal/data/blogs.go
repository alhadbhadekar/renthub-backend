package data

type BlogPost struct {
	ID          int    `json:"id"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Date        string `json:"date"`
	Image       string `json:"image"`
	Content     string `json:"content"`
}

var Blogs = []BlogPost{
	{
		ID:          1,
		Slug:        "why-renting-is-the-future",
		Title:       "Why Renting is The Future of Smart Living",
		Description: "Owning everything is outdated. Renting saves money, reduces clutter, and is eco-friendly.",
		Date:        "2025-01-12",
		Image:       "https://images.unsplash.com/photo-1507089947368-19c1da9775ae?auto=format&fit=crop&w=1200&q=80",
		Content: `
Renting things instead of owning them is becoming one of the fastest-growing lifestyle choices...
        `,
	},
	{
		ID:          2,
		Slug:        "top-10-items-to-rent-in-2025",
		Title:       "Top 10 Items People Are Renting in 2025",
		Description: "From cameras to party supplies, here are the most in-demand rental items this year.",
		Date:        "2025-01-20",
		Image:       "https://images.unsplash.com/photo-1514525253161-7a46d19cd819?auto=format&fit=crop&w=1400&q=80",
		Content: `
People no longer buy everything — renting is booming...
        `,
	},
	{
		ID:          3,
		Slug:        "how-renting-saves-money",
		Title:       "How Renting Can Save You Thousands Every Year",
		Description: "A breakdown of how renting instead of buying reduces long-term costs.",
		Date:        "2025-02-05",
		Image:       "https://images.unsplash.com/photo-1600486913747-55e5470d6f40?auto=format&fit=crop&w=1400&q=80",
		Content: `
Most people spend thousands a year on items they rarely use...
        `,
	},
	{
		ID:          4,
		Slug:        "starter-guide-to-renting",
		Title:       "Beginner’s Guide: How to Start Renting Items Online",
		Description: "New to renting? Here’s everything you need to know to get started confidently.",
		Date:        "2025-02-18",
		Image:       "https://images.unsplash.com/photo-1506784983877-45594efa4cbe?auto=format&fit=crop&w=1400&q=80",
		Content: `
Getting started with renting is simple — but knowing what to look for helps...
        `,
	},
	{
		ID:          5,
		Slug:        "eco-benefits-of-renting",
		Title:       "Eco-Friendly Living: Environmental Benefits of Renting",
		Description: "Renting reduces waste, lowers carbon footprint, and promotes sustainable living.",
		Date:        "2025-03-01",
		Image:       "https://images.unsplash.com/photo-1441974231531-c6227db76b6e?auto=format&fit=crop&w=1400&q=80",
		Content: `
Did you know renting helps save the planet?
        `,
	},
	{
		ID:          6,
		Slug:        "event-planning-with-rentals",
		Title:       "How Rentals Make Event Planning So Much Easier",
		Description: "Planning a party, wedding, or gathering? Rentals simplify almost everything.",
		Date:        "2025-03-10",
		Image:       "https://images.unsplash.com/photo-1481833761820-0509d3217039?auto=format&fit=crop&w=1400&q=80",
		Content: `
From weddings to birthday parties, renting items is far easier (and cheaper) than buying them.
        `,
	},
}
