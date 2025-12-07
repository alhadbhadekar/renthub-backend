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
✅ GET /blogs
===========================================
*/

func GetAllBlogs(c *gin.Context) {
	observability.RespondOK(
		c,
		http.StatusOK,
		data.Blogs,
		"Fetched all blogs",
		"",
	)
}

/*
===========================================
✅ GET /blogs/id/:id
===========================================
*/

func GetBlogByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		observability.RespondWithError(
			c,
			http.StatusBadRequest,
			"BLOG_INVALID_ID",
			"Invalid blog ID format",
		)
		return
	}

	for _, blog := range data.Blogs {
		if blog.ID == id {
			observability.RespondOK(
				c,
				http.StatusOK,
				blog,
				"Fetched blog by ID",
				"",
			)
			return
		}
	}

	observability.RespondWithError(
		c,
		http.StatusNotFound,
		"BLOG_NOT_FOUND",
		"Blog not found",
	)
}

/*
===========================================
✅ GET /blogs/:slug
===========================================
*/

func GetBlogBySlug(c *gin.Context) {
	slug := c.Param("slug")

	for _, blog := range data.Blogs {
		if blog.Slug == slug {
			observability.RespondOK(
				c,
				http.StatusOK,
				blog,
				"Fetched blog by slug",
				"",
			)
			return
		}
	}

	observability.RespondWithError(
		c,
		http.StatusNotFound,
		"BLOG_NOT_FOUND",
		"Blog not found",
	)
}

/*
===========================================
✅ POST /blogs
===========================================
*/

func CreateBlog(c *gin.Context) {
	var newBlog data.BlogPost

	if err := c.ShouldBindJSON(&newBlog); err != nil {
		observability.RespondWithError(
			c,
			http.StatusBadRequest,
			"BLOG_INVALID_PAYLOAD",
			err.Error(),
		)
		return
	}

	newBlog.ID = len(data.Blogs) + 1
	data.Blogs = append(data.Blogs, newBlog)

	observability.RespondOK(
		c,
		http.StatusCreated,
		newBlog,
		"Blog created successfully",
		"",
	)
}

/*
===========================================
✅ PUT /blogs/id/:id
===========================================
*/

func UpdateBlog(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		observability.RespondWithError(
			c,
			http.StatusBadRequest,
			"BLOG_INVALID_ID",
			"Invalid blog ID format",
		)
		return
	}

	var update data.BlogPost
	if err := c.ShouldBindJSON(&update); err != nil {
		observability.RespondWithError(
			c,
			http.StatusBadRequest,
			"BLOG_INVALID_PAYLOAD",
			err.Error(),
		)
		return
	}

	for i, blog := range data.Blogs {
		if blog.ID == id {
			update.ID = id
			data.Blogs[i] = update

			observability.RespondOK(
				c,
				http.StatusOK,
				update,
				"Blog updated successfully",
				"",
			)
			return
		}
	}

	observability.RespondWithError(
		c,
		http.StatusNotFound,
		"BLOG_NOT_FOUND",
		"Blog not found",
	)
}

/*
===========================================
✅ DELETE /blogs/id/:id
===========================================
*/

func DeleteBlog(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		observability.RespondWithError(
			c,
			http.StatusBadRequest,
			"BLOG_INVALID_ID",
			"Invalid blog ID format",
		)
		return
	}

	for i, blog := range data.Blogs {
		if blog.ID == id {
			data.Blogs = append(data.Blogs[:i], data.Blogs[i+1:]...)

			observability.RespondOK(
				c,
				http.StatusOK,
				gin.H{"message": "blog deleted"},
				"Blog deleted successfully",
				"",
			)
			return
		}
	}

	observability.RespondWithError(
		c,
		http.StatusNotFound,
		"BLOG_NOT_FOUND",
		"Blog not found",
	)
}
