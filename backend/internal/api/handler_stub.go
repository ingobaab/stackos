package api

import (
	"context"
	"strings"

	genapi "github.com/stackos/stackos/backend/gen/api"
)

func notImplemented422() genapi.ValidationProblem {
	return validationProblem("not implemented yet", "endpoint", "phase 0b")
}

func emptyEventStream() genapi.GetEvents200TexteventStreamResponse {
	return genapi.GetEvents200TexteventStreamResponse{Body: strings.NewReader(": keepalive\n\n")}
}

func (h *Handler) GetCatalogApps(ctx context.Context, _ genapi.GetCatalogAppsRequestObject) (genapi.GetCatalogAppsResponseObject, error) {
	return genapi.GetCatalogApps200JSONResponse{Items: []genapi.CatalogAppSummary{}}, nil
}

func (h *Handler) GetCatalogAppsCatalogId(ctx context.Context, _ genapi.GetCatalogAppsCatalogIdRequestObject) (genapi.GetCatalogAppsCatalogIdResponseObject, error) {
	return genapi.GetCatalogAppsCatalogId404ApplicationProblemPlusJSONResponse{
		NotFoundApplicationProblemPlusJSONResponse: genapi.NotFoundApplicationProblemPlusJSONResponse{
			Type:   "https://stackos/errors/not-found",
			Title:  "Not Found",
			Status: 404,
			Detail: ptr("catalog app not found"),
		},
	}, nil
}

func (h *Handler) GetCatalogAssetsPath(ctx context.Context, _ genapi.GetCatalogAssetsPathRequestObject) (genapi.GetCatalogAssetsPathResponseObject, error) {
	return genapi.GetCatalogAssetsPath404ApplicationProblemPlusJSONResponse{
		NotFoundApplicationProblemPlusJSONResponse: genapi.NotFoundApplicationProblemPlusJSONResponse{
			Type:   "https://stackos/errors/not-found",
			Title:  "Not Found",
			Status: 404,
			Detail: ptr("asset not found"),
		},
	}, nil
}

func (h *Handler) GetCatalogCategories(ctx context.Context, _ genapi.GetCatalogCategoriesRequestObject) (genapi.GetCatalogCategoriesResponseObject, error) {
	return genapi.GetCatalogCategories200JSONResponse{Items: []genapi.CatalogCategory{}}, nil
}

func (h *Handler) GetCatalogFeatured(ctx context.Context, _ genapi.GetCatalogFeaturedRequestObject) (genapi.GetCatalogFeaturedResponseObject, error) {
	return genapi.GetCatalogFeatured200JSONResponse{Items: []genapi.CatalogAppSummary{}}, nil
}

func (h *Handler) GetContainers(ctx context.Context, _ genapi.GetContainersRequestObject) (genapi.GetContainersResponseObject, error) {
	return genapi.GetContainers200JSONResponse{Items: []genapi.Container{}}, nil
}

func (h *Handler) GetContainersContainerId(ctx context.Context, _ genapi.GetContainersContainerIdRequestObject) (genapi.GetContainersContainerIdResponseObject, error) {
	return genapi.GetContainersContainerId200JSONResponse(genapi.ContainerDetail{}), nil
}

func (h *Handler) PostContainersContainerIdActionsAction(ctx context.Context, _ genapi.PostContainersContainerIdActionsActionRequestObject) (genapi.PostContainersContainerIdActionsActionResponseObject, error) {
	return genapi.PostContainersContainerIdActionsAction202JSONResponse(genapi.Job{}), nil
}

func (h *Handler) GetContainersContainerIdLogs(ctx context.Context, _ genapi.GetContainersContainerIdLogsRequestObject) (genapi.GetContainersContainerIdLogsResponseObject, error) {
	body := ""
	return genapi.GetContainersContainerIdLogs200TextResponse(body), nil
}

func (h *Handler) GetContainersContainerIdLogsStream(ctx context.Context, _ genapi.GetContainersContainerIdLogsStreamRequestObject) (genapi.GetContainersContainerIdLogsStreamResponseObject, error) {
	return genapi.GetContainersContainerIdLogsStream200TexteventStreamResponse{Body: strings.NewReader(": keepalive\n\n")}, nil
}

func (h *Handler) GetEvents(ctx context.Context, _ genapi.GetEventsRequestObject) (genapi.GetEventsResponseObject, error) {
	return emptyEventStream(), nil
}

func (h *Handler) GetJobs(ctx context.Context, _ genapi.GetJobsRequestObject) (genapi.GetJobsResponseObject, error) {
	return genapi.GetJobs200JSONResponse{Items: []genapi.Job{}}, nil
}

func (h *Handler) GetJobsJobId(ctx context.Context, _ genapi.GetJobsJobIdRequestObject) (genapi.GetJobsJobIdResponseObject, error) {
	return genapi.GetJobsJobId200JSONResponse(genapi.JobDetail{}), nil
}

func (h *Handler) GetJobsJobIdEvents(ctx context.Context, _ genapi.GetJobsJobIdEventsRequestObject) (genapi.GetJobsJobIdEventsResponseObject, error) {
	return genapi.GetJobsJobIdEvents200TexteventStreamResponse{Body: strings.NewReader(": keepalive\n\n")}, nil
}

func (h *Handler) GetMetricsHost(ctx context.Context, _ genapi.GetMetricsHostRequestObject) (genapi.GetMetricsHostResponseObject, error) {
	return genapi.GetMetricsHost200JSONResponse{}, nil
}

func (h *Handler) GetMetricsHostStream(ctx context.Context, _ genapi.GetMetricsHostStreamRequestObject) (genapi.GetMetricsHostStreamResponseObject, error) {
	return genapi.GetMetricsHostStream200TexteventStreamResponse{Body: strings.NewReader(": keepalive\n\n")}, nil
}

func (h *Handler) GetStacks(ctx context.Context, _ genapi.GetStacksRequestObject) (genapi.GetStacksResponseObject, error) {
	return genapi.GetStacks200JSONResponse{Items: []genapi.StackSummary{}}, nil
}

func (h *Handler) PostStacks(ctx context.Context, _ genapi.PostStacksRequestObject) (genapi.PostStacksResponseObject, error) {
	return genapi.PostStacks422ApplicationProblemPlusJSONResponse{
		ValidationErrorApplicationProblemPlusJSONResponse: genapi.ValidationErrorApplicationProblemPlusJSONResponse(notImplemented422()),
	}, nil
}

func (h *Handler) GetStacksStackId(ctx context.Context, _ genapi.GetStacksStackIdRequestObject) (genapi.GetStacksStackIdResponseObject, error) {
	return genapi.GetStacksStackId404ApplicationProblemPlusJSONResponse{
		NotFoundApplicationProblemPlusJSONResponse: genapi.NotFoundApplicationProblemPlusJSONResponse{
			Type: "https://stackos/errors/not-found", Title: "Not Found", Status: 404, Detail: ptr("stack not found"),
		},
	}, nil
}

func (h *Handler) PatchStack(ctx context.Context, _ genapi.PatchStackRequestObject) (genapi.PatchStackResponseObject, error) {
	return genapi.PatchStack422ApplicationProblemPlusJSONResponse{
		ValidationErrorApplicationProblemPlusJSONResponse: genapi.ValidationErrorApplicationProblemPlusJSONResponse(notImplemented422()),
	}, nil
}

func (h *Handler) DeleteStacksStackId(ctx context.Context, _ genapi.DeleteStacksStackIdRequestObject) (genapi.DeleteStacksStackIdResponseObject, error) {
	return genapi.DeleteStacksStackId204Response{}, nil
}

func (h *Handler) PostStacksStackIdActionsAction(ctx context.Context, _ genapi.PostStacksStackIdActionsActionRequestObject) (genapi.PostStacksStackIdActionsActionResponseObject, error) {
	return genapi.PostStacksStackIdActionsAction202JSONResponse(genapi.Job{}), nil
}

func (h *Handler) GetStacksStackIdCompose(ctx context.Context, _ genapi.GetStacksStackIdComposeRequestObject) (genapi.GetStacksStackIdComposeResponseObject, error) {
	return genapi.GetStacksStackIdCompose200TextyamlResponse{Body: strings.NewReader("")}, nil
}

func (h *Handler) PutStacksStackIdCompose(ctx context.Context, _ genapi.PutStacksStackIdComposeRequestObject) (genapi.PutStacksStackIdComposeResponseObject, error) {
	return genapi.PutStacksStackIdCompose422ApplicationProblemPlusJSONResponse{
		ValidationErrorApplicationProblemPlusJSONResponse: genapi.ValidationErrorApplicationProblemPlusJSONResponse(notImplemented422()),
	}, nil
}

func (h *Handler) PostTerminalSessions(ctx context.Context, _ genapi.PostTerminalSessionsRequestObject) (genapi.PostTerminalSessionsResponseObject, error) {
	return genapi.PostTerminalSessions201JSONResponse(genapi.TerminalSession{}), nil
}
