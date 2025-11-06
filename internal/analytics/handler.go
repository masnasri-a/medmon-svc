package analytics

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/nasriadzlani/medmon-be-svc/internal/elastic"
)

type Handler struct {
	elasticService elastic.Service
}

func NewHandler(elasticService elastic.Service) *Handler {
	return &Handler{elasticService: elasticService}
}

func (h *Handler) GetTrend(c fiber.Ctx) error {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	keyword := c.Query("keyword")

	trend, err := h.elasticService.GetTrend(c.Context(), startDate, endDate, keyword)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"data": trend,
	})
}

func (h *Handler) GetSentiment(c fiber.Ctx) error {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	keyword := c.Query("keyword")

	sentiment, err := h.elasticService.GetSentimentDistribution(c.Context(), startDate, endDate, keyword)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"data": sentiment,
	})
}

func (h *Handler) GetTopMedia(c fiber.Ctx) error {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	keyword := c.Query("keyword")

	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil {
			limit = parsedLimit
		}
	}

	sources, err := h.elasticService.GetTopSources(c.Context(), startDate, endDate, keyword, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"data": sources,
	})
}

func (h *Handler) Search(c fiber.Ctx) error {
	var req elastic.SearchRequest

	req.Query = c.Query("query")
	req.StartDate = c.Query("start_date")
	req.EndDate = c.Query("end_date")
	req.Sentiment = c.Query("sentiment")

	// Parse page parameter
	req.Page = 1
	if pageStr := c.Query("page"); pageStr != "" {
		if parsedPage, err := strconv.Atoi(pageStr); err == nil && parsedPage > 0 {
			req.Page = parsedPage
		}
	}

	// Parse page_size parameter
	req.PageSize = 10
	if pageSizeStr := c.Query("page_size"); pageSizeStr != "" {
		if parsedPageSize, err := strconv.Atoi(pageSizeStr); err == nil && parsedPageSize > 0 {
			req.PageSize = parsedPageSize
		}
	}

	// Parse sources array
	if sources := c.Query("sources"); sources != "" {
		// Simple parsing - in production, use proper array parsing
		req.Sources = []string{sources}
	}

	result, err := h.elasticService.Search(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"data": result,
	})
}
