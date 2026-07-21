package responses

import (
	"time"

	"github.com/gofiber/fiber/v3"
)

type Response[T any] struct {
	Data      T      `json:"data"`
	RequestID string `json:"request_id"`
}

type PaginatedResponse[T any] struct {
	Data      []T            `json:"data"`
	Meta      PaginationMeta `json:"meta"`
	RequestID string         `json:"request_id"`
}

type PaginationMeta struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
	HasNext    bool  `json:"has_next"`
	HasPrev    bool  `json:"has_prev"`
}

type ErrorResponse struct {
	Status    string    `json:"status"`
	Code      string    `json:"code"`
	Message   string    `json:"message"`
	Details   any       `json:"details,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	RequestID string    `json:"request_id"`
}

func GetRequestID(c fiber.Ctx) string {
	id, _ := c.Locals("request_id").(string)
	return id
}

func OK[T any](c fiber.Ctx, data T) error {
	return c.JSON(Response[T]{
		Data:      data,
		RequestID: GetRequestID(c),
	})
}

func Created[T any](c fiber.Ctx, data T) error {
	return c.Status(fiber.StatusCreated).JSON(Response[T]{
		Data:      data,
		RequestID: GetRequestID(c),
	})
}

func OKPaginated[T any](c fiber.Ctx, data []T, meta PaginationMeta) error {
	return c.JSON(PaginatedResponse[T]{
		Data:      data,
		Meta:      meta,
		RequestID: GetRequestID(c),
	})
}
