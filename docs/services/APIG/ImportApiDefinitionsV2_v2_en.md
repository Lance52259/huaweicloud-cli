# ImportApiDefinitionsV2

This API is used to import APIs. The content of the imported file must comply with the Swagger standard. For details about the custom extended fields of APIG, see section "Importing and Exporting APIs" > "Extended Definition" in the API Gateway User Guide.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/openapi/import`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --file_name
    required    file    formData    Request body in JSON, YAML, or YML format for importing APIs.
  --api_mode
    optional    string    formData    Import mode.
    - merge: Retain the original API information if a conflict occurs.
    - override: Override the original API information if a conflict occurs.
  --extend_mode
    optional    string    formData    Import mode of extended information.
    - merge: Retain the original extended information if a conflict occurs.
    - override: Override the original extended information if a conflict occurs.
  --group_id
    optional    string    formData    API group ID. This parameter is required when **is_create_group** is set to **false**.
  --is_create_group
    optional    boolean    formData    Whether to create a group.
  --mock_mode
    optional    boolean    formData    Whether to enable the Mock backend.
  --simple_mode
    optional    boolean    formData    Whether to enable fast import.
```

## Examples

1. Run `hcloud APIG ImportApiDefinitionsV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ImportApiDefinitionsV2/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "formData": {
    "api_mode": "value",
    "extend_mode": "value",
    "file_name": "path/to/file",
    "group_id": "value",
    "is_create_group": true,
    "mock_mode": true,
    "simple_mode": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG ImportApiDefinitionsV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failure": [
    {
      "error_code": "APIG.3301",
      "error_msg": "The API already exists, An API with the same combination of the method, path, and x-apigateway-match-mode fields already exists. API name: API_demo",
      "method": "GET",
      "path": "/test/demo"
    }
  ],
  "group_id": "d9ce8c9eede54b3f841ec324fe0bfdc2",
  "success": [
    {
      "action": "create",
      "id": "8ae6bcafab6f49d78242bff26ad8a4f0",
      "method": "GET",
      "path": "/test"
    }
  ],
  "swagger": {
    "id": "e2ea8a7c1cfc49b3830437cb79d7fd59",
    "result": "Success"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.3201",
  "error_msg": "The API group name already exists"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3001",
  "error_msg": "API group not found"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
