package handler

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/xcode145/nine2-excercise/models"
	"gofr.dev/pkg/gofr"
)

const (
	queryInsertListings = "INSERT INTO listings (user_id, price, listing_type, created_at, updated_at) VALUES (?, ?, ?, ?, ?)"
)

func PostHandler(c *gofr.Context) (any, error) {
	var lstg models.ListingsProperty
	if err := c.Bind(&lstg); err != nil {
		c.Logger.Errorf("error in binding: %v", err)
		return nil, errors.New("invalid body")
	}

	if lstg.ListingType != "rent" && lstg.ListingType != "sale" {
		return nil, fmt.Errorf("invalid listing_type, must be 'rent' or 'sale'")
	}

	now := time.Now().UnixMicro()

	// Execute the INSERT query
	row, err := c.SQL.ExecContext(c, queryInsertListings, lstg.UserID, lstg.Price, lstg.ListingType, now, now)
	if err != nil {
		return nil, errors.New(fmt.Sprintf("DB Error: %v", err))
	}
	lastId, _ := row.LastInsertId()
	return models.ResponseListings{
		Result: true,
		Listing: models.ListingsProperty{
			ID:          lastId,
			UserID:      lstg.UserID,
			Price:       lstg.Price,
			ListingType: lstg.ListingType,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
	}, nil
}

func GetHandler(ctx *gofr.Context) (any, error) {
	page, _ := strconv.Atoi(ctx.Param("page_num"))
	if page == 0 {
		page = 1
	}
	size, _ := strconv.Atoi(ctx.Param("page_size"))
	if size == 0 {
		size = 10
	}
	userIDParam := ctx.Param("user_id")

	offset := (page - 1) * size

	baseQuery := "SELECT * FROM listings"
	whereClause := " where 1=1 "
	var args []interface{}

	if userIDParam != "" {
		whereClause += " and user_id = ?"
		userID, convErr := strconv.ParseInt(userIDParam, 10, 64)
		if convErr != nil {
			return nil, fmt.Errorf("invalid user_id format: %w", convErr)
		}
		args = append(args, userID)
	}

	orderByAndLimit := " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, size, offset)

	// query := baseQuery + whereClause + orderByAndLimit
	query := baseQuery + whereClause + orderByAndLimit

	rows, err := ctx.SQL.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var listings []models.ListingsProperty
	for rows.Next() {
		var l models.ListingsProperty
		err = rows.Scan(&l.ID, &l.UserID, &l.Price, &l.ListingType, &l.CreatedAt, &l.UpdatedAt)
		if err != nil {
			return nil, err
		}
		listings = append(listings, l)
	}

	return models.ResponseListings{
		Result:  true,
		Listing: listings,
	}, nil
}
