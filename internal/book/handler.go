package book

import (
	"github.com/gofiber/fiber/v3"

	"github.com/HemanthGowda/library-management-go/internal/auth"
	"github.com/HemanthGowda/library-management-go/internal/domain"
	"github.com/HemanthGowda/library-management-go/internal/httpx"
	"github.com/HemanthGowda/library-management-go/internal/user"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Update(c fiber.Ctx) error {
	principal, ok := auth.PrincipalFrom(c.Context())
	if !ok {
		return domain.Unauthorized("Authentication is required")
	}
	if !principal.HasAny(user.RoleAdmin, user.RoleLibrarian) {
		return domain.Forbidden()
	}

	var request UpdateBookRequest
	if err := httpx.Decode(c, &request); err != nil {
		return err
	}

	response, err := h.service.Update(c.Context(), c.Params("id"), request)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, fiber.StatusOK, response)
}

func (h *Handler) AddBook(c fiber.Ctx) error {
	principal, ok := auth.PrincipalFrom(c.Context())
	if !ok {
		return domain.Unauthorized("Authentication is required")
	}

	if !principal.HasAny(user.RoleAdmin, user.RoleLibrarian) {
		return domain.Forbidden()
	}

	var request CreateBookRequest

	if err := httpx.Decode(c, &request); err != nil {
		return err
	}

	response, err := h.service.AddBook(c.Context(), request)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(c, fiber.StatusCreated, response)
}

func (h *Handler) ViewBook(c fiber.Ctx) error {
	principal, ok := auth.PrincipalFrom(c.Context())
	if !ok {
		return domain.Unauthorized("Autentication is required")
	}

	if !principal.HasAny(user.RoleAdmin, user.RoleLibrarian, user.RoleMember) {
		return domain.Forbidden()
	}

	id := c.Params("id")
	response, err := h.service.ViewBook(c.Context(), id)

	if err != nil {
		return err
	}

	return httpx.WriteJSON(c, fiber.StatusOK, response)
}

func (h *Handler) RemoveBook(c fiber.Ctx) error {
	principal, ok := auth.PrincipalFrom(c.Context())

	if !ok {
		return  domain.Unauthorized("Autentication is required")
	}

	if !principal.HasAny(user.RoleAdmin, user.RoleLibrarian) {
		return domain.Forbidden()
	}

	id := c.Params("id")
	response, err := h.service.RemoveBook(c.Context(), id)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(c, fiber.StatusOK, map[string]interface{}{
		"Book": response.Title,
		"Message": "Book Deleted successfully",
	})
}