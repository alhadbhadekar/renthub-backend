package handlers

import (
	"net/http"
	"strconv"

	"rental-backend/internal/data"
	"rental-backend/internal/observability"

	"github.com/gin-gonic/gin"
)

/*
===========================================
✅ GET /listings
===========================================
*/

func GetAllListings(c *gin.Context) {

	if data.Listings == nil {
		observability.RespondWithError(
			c,
			http.StatusInternalServerError,
			"LISTING_DATA_UNAVAILABLE",
			"Listing data source is unavailable",
		)
		return
	}

	if len(data.Listings) == 0 {
		observability.RespondWithError(
			c,
			http.StatusNotFound,
			"LISTING_EMPTY",
			"No listings available",
		)
		return
	}

	observability.RespondOK(
		c,
		http.StatusOK,
		data.Listings,
		"Fetched all listings successfully",
		"",
	)
}

/*
===========================================
✅ GET /listings/:id
===========================================
*/

func GetListingByID(c *gin.Context) {
	id := c.Param("id")

	num, err := strconv.Atoi(id)
	if err != nil {
		observability.RespondWithError(
			c,
			http.StatusBadRequest,
			"LISTING_INVALID_ID",
			"Invalid listing ID format",
		)
		return
	}

	for _, listing := range data.Listings {
		if listing.ID == num {

			observability.RespondOK(
				c,
				http.StatusOK,
				listing,
				"Fetched listing by ID",
				"",
			)
			return
		}
	}

	observability.RespondWithError(
		c,
		http.StatusNotFound,
		"LISTING_NOT_FOUND",
		"Listing not found",
	)
}

/*
===========================================
✅ GET /listings/category/:category
===========================================
*/

func GetListingsByCategory(c *gin.Context) {
	category := c.Param("category")

	if category == "" {
		observability.RespondWithError(
			c,
			http.StatusBadRequest,
			"LISTING_INVALID_CATEGORY",
			"Category parameter is required",
		)
		return
	}

	var result []data.Listing
	for _, listing := range data.Listings {
		if listing.Category == category {
			result = append(result, listing)
		}
	}

	if len(result) == 0 {
		observability.RespondWithError(
			c,
			http.StatusNotFound,
			"LISTING_CATEGORY_EMPTY",
			"No listings found for this category",
		)
		return
	}

	observability.RespondOK(
		c,
		http.StatusOK,
		result,
		"Fetched listings by category",
		"",
	)
}
