// Package apidocs serves the API's own documentation (D17,
// specs/cloud-deployment/ BR7): GET /docs renders Swagger UI and
// GET /docs/openapi.yaml returns the OpenAPI document, so the documentation is
// reachable through the API Gateway without a separate swagger-ui deployment.
// Swagger UI's assets come from the jsDelivr CDN pinned to the same version the
// Compose swagger-ui service uses, with Subresource Integrity — no Go
// dependency and no bundled JavaScript.
package apidocs
