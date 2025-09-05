package handlers

import (
	"TreeComment/models"
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type CommentHandler struct {
	DB *sql.DB
}

func NewCommentHandler(db *sql.DB) *CommentHandler {
	return &CommentHandler{DB: db}
}

func (h *CommentHandler) CreateComment(c *gin.Context) {
	var req models.CommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `INSERT INTO comments (parent_id, author, text) VALUES (?, ?, ?)`
	result, err := h.DB.Exec(query, req.ParentID, req.Author, req.Text)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Получаем созданный комментарий
	var comment models.Comment
	query = `SELECT id, parent_id, author, text, created_at FROM comments WHERE id = ?`
	var parentID sql.NullInt64
	err = h.DB.QueryRow(query, id).Scan(&comment.ID, &parentID, &comment.Author, &comment.Text, &comment.CreatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Преобразуем sql.NullInt64 в *int
	if parentID.Valid {
		val := int(parentID.Int64)
		comment.ParentID = &val
	} else {
		comment.ParentID = nil
	}

	c.JSON(http.StatusCreated, comment)
}

func (h *CommentHandler) GetComments(c *gin.Context) {
	parentIDStr := c.Query("parent")
	search := c.Query("search")
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")
	sort := c.DefaultQuery("sort", "created_at")
	order := c.DefaultQuery("order", "desc")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 100 {
		limit = 10
	}

	if sort != "created_at" && sort != "author" {
		sort = "created_at"
	}

	if order != "asc" && order != "desc" {
		order = "desc"
	}

	offset := (page - 1) * limit

	var parentID *int
	if parentIDStr != "" {
		id, err := strconv.Atoi(parentIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid parent ID"})
			return
		}
		parentID = &id
	}

	var query strings.Builder
	query.WriteString("SELECT id, parent_id, author, text, created_at FROM comments WHERE 1=1")

	args := []interface{}{}

	if parentID != nil {
		query.WriteString(" AND parent_id = ?")
		args = append(args, *parentID)
	} else {
		query.WriteString(" AND parent_id IS NULL")
	}

	if search != "" {
		query.WriteString(" AND text LIKE ?")
		args = append(args, "%"+search+"%")
	}

	query.WriteString(" ORDER BY " + sort + " " + strings.ToUpper(order))
	query.WriteString(" LIMIT ? OFFSET ?")
	args = append(args, limit, offset)

	rows, err := h.DB.Query(query.String(), args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var comment models.Comment
		err := rows.Scan(&comment.ID, &comment.ParentID, &comment.Author, &comment.Text, &comment.CreatedAt)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		comment.Children = h.loadChildren(comment.ID, search)
		comments = append(comments, comment)
	}

	c.JSON(http.StatusOK, comments)
}

func (h *CommentHandler) loadChildren(parentID int, search string) []models.Comment {
	var query strings.Builder
	query.WriteString("SELECT id, parent_id, author, text, created_at FROM comments WHERE parent_id = ?")

	args := []interface{}{parentID}

	if search != "" {
		query.WriteString(" AND text LIKE ?")
		args = append(args, "%"+search+"%")
	}

	rows, err := h.DB.Query(query.String(), args...)
	if err != nil {
		return []models.Comment{}
	}
	defer rows.Close()

	var children []models.Comment
	for rows.Next() {
		var child models.Comment
		err := rows.Scan(&child.ID, &child.ParentID, &child.Author, &child.Text, &child.CreatedAt)
		if err != nil {
			continue
		}
		child.Children = h.loadChildren(child.ID, search)
		children = append(children, child)
	}

	return children
}

func (h *CommentHandler) DeleteComment(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid comment ID"})
		return
	}

	_, err = h.DB.Exec("DELETE FROM comments WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Comment deleted successfully"})
}

func (h *CommentHandler) GetAllNestedComments(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid comment ID"})
		return
	}

	var exists bool
	err = h.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM comments WHERE id = ?)", id).Scan(&exists)
	if err != nil || !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Comment not found"})
		return
	}

	var comment models.Comment
	query := `SELECT id, parent_id, author, text, created_at FROM comments WHERE id = ?`
	err = h.DB.QueryRow(query, id).Scan(&comment.ID, &comment.ParentID, &comment.Author, &comment.Text, &comment.CreatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	comment.Children = h.loadChildren(comment.ID, "")

	c.JSON(http.StatusOK, comment)
}
