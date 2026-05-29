package api

import (
	genapi "github.com/stackos/stackos/backend/gen/api"
)

func ptr[T any](v T) *T { return &v }

func problemUnauthorized(detail string) genapi.Problem {
	return genapi.Problem{
		Type:   "https://stackos/errors/unauthorized",
		Title:  "Unauthorized",
		Status: 401,
		Detail: ptr(detail),
	}
}

func problemAlreadyInitialized() genapi.Problem {
	return genapi.Problem{
		Type:   "https://stackos/errors/already-initialized",
		Title:  "Already Initialized",
		Status: 409,
		Detail: ptr("System is already initialized. Setup is only allowed once."),
	}
}

func validationProblem(detail string, field string, message string) genapi.ValidationProblem {
	errs := []genapi.FieldError{{Field: field, Message: message}}
	return genapi.ValidationProblem{
		Type:   "https://stackos/errors/validation",
		Title:  "Validation failed",
		Status: 422,
		Detail: ptr(detail),
		Errors: &errs,
	}
}

func validationProblems(detail string, errs []genapi.FieldError) genapi.ValidationProblem {
	return genapi.ValidationProblem{
		Type:   "https://stackos/errors/validation",
		Title:  "Validation failed",
		Status: 422,
		Detail: ptr(detail),
		Errors: &errs,
	}
}
