package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/xcode145/nine2-excercise/models"
	"gofr.dev/pkg/gofr"
)

func GetPublicPropertyListingHandler(ctx *gofr.Context) (any, error) {
	page := ctx.Param("page_num")
	size := ctx.Param("page_size")
	userID := ctx.Param("user_id")

	// 1. Panggil Listing Service
	listingServiceURL := os.Getenv("LISTING_SERVICE_URL")
	listingURL := fmt.Sprintf("%s/listings?page_num=%s&page_size=%s&user_id=%s", listingServiceURL, page, size, userID)

	resp, err := http.Get(listingURL)
	if err != nil {
		return nil, fmt.Errorf("failed to call listing service: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read listing service response: %w", err)
	}

	var listingResponse struct {
		Data struct {
			Listings []models.ListingsProperty `json:"listing"`
			Result   bool                      `json:"result"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &listingResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal listing service response: %w", err)
	}

	if !listingResponse.Data.Result {
		return nil, fmt.Errorf("listing service returned error")
	}

	if len(listingResponse.Data.Listings) == 0 {
		return map[string]interface{}{
			"result":   true,
			"listings": []models.PublicListing{},
		}, nil
	}

	// 2. Kumpulkan semua user_id yang unik
	userIDs := make(map[int64]bool)
	for _, l := range listingResponse.Data.Listings {
		userIDs[l.UserID] = true
	}

	// 3. Panggil User Service untuk setiap user_id
	userServiceURL := os.Getenv("USER_SERVICE_URL")
	userMap := make(map[int64]models.User)
	for id := range userIDs {
		userResp, err := http.Get(fmt.Sprintf("%s/users/%d", userServiceURL, id))
		if err != nil {
			ctx.Logger.Warnf("failed to get user %d: %v", id, err)
			continue // Abaikan user yang gagal, listing tetap dikembalikan tanpa data user
		}

		userBody, _ := io.ReadAll(userResp.Body)
		userResp.Body.Close()

		var userRespData struct {
			Data struct {
				User   models.User `json:"users"`
				Result bool        `json:"result"`
			} `json:"data"`
		}

		if err = json.Unmarshal(userBody, &userRespData); err != nil {
			return nil, fmt.Errorf("failed to unmarshal user service response for user %d: %w", id, err)
		}

		userMap[id] = userRespData.Data.User

	}

	var publicListings []models.PublicListing
	for _, l := range listingResponse.Data.Listings {
		user, found := userMap[l.UserID]
		if !found {
			user = models.User{ID: l.UserID, Name: "User Not Found"}
		}

		publicListings = append(publicListings, models.PublicListing{
			ID:          l.ID,
			Price:       l.Price,
			ListingType: l.ListingType,
			CreatedAt:   l.CreatedAt,
			UpdatedAt:   l.UpdatedAt,
			User:        user,
		})
	}

	return map[string]interface{}{
		"result":   true,
		"listings": publicListings,
	}, nil
}

func PostPublicUserHandler(ctx *gofr.Context) (any, error) {
	var reqBody struct {
		Name string `json:"name"`
	}
	if err := ctx.Bind(&reqBody); err != nil {
		return nil, err
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}

	userServiceURL := os.Getenv("USER_SERVICE_URL")
	resp, err := http.Post(fmt.Sprintf("%s/users", userServiceURL), "application/json", bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to call user service: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read user service response: %w", err)
	}

	var userResponse map[string]interface{}
	if err := json.Unmarshal(body, &userResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal user service response: %w", err)
	}

	return userResponse["data"], nil
}

func PostPublicListingHandler(ctx *gofr.Context) (any, error) {
	var reqBody struct {
		UserID      int64  `json:"user_id"`
		ListingType string `json:"listing_type"`
		Price       int    `json:"price"`
	}
	if err := ctx.Bind(&reqBody); err != nil {
		return nil, err
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}

	listingServiceURL := os.Getenv("LISTING_SERVICE_URL")
	resp, err := http.Post(fmt.Sprintf("%s/listings", listingServiceURL), "application/json", bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to call listing service: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read listing service response: %w", err)
	}

	var listingResponse map[string]interface{}
	if err := json.Unmarshal(body, &listingResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal listing service response: %w", err)
	}
	return listingResponse["data"], nil
}
