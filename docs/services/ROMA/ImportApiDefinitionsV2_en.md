# ImportApiDefinitionsV2

This API is used to import APIs. The content of the imported file must comply with the Swagger standard. For details about the customized extended fields, see "Appendix: Swagger Extension Definition of Frontend APIs" in the ROMA Connect User Guide.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/openapi/import`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --file_name
    required    file    formData    Request body in JSON or YAML format for importing APIs
  --api_mode
    optional    string    formData    Import mode.
     - merge: Retain the original API information if a conflict occurs.
     - override: Override the original API information if a conflict occurs.
  --app_id
    optional    string    formData    Application ID. This parameter is mandatory when is_create_group is set to false and the integration application group is used.
  --extend_mode
    optional    string    formData    Import mode of extended information.
     - merge: Retain the original extended information if a conflict occurs.
     - override: Override the original extended information if a conflict occurs.
  --group_id
    optional    string    formData    API group ID. This parameter is mandatory when is_create_group is set to false.
  --is_create_group
    optional    boolean    formData    Whether to create a new group.
  --mock_mode
    optional    boolean    formData    Whether to enable the Mock backend.
  --simple_mode
    optional    boolean    formData    Whether to enable fast import.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ImportApiDefinitionsV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ImportApiDefinitionsV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "api_mode": "value",
    "app_id": "value",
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ImportApiDefinitionsV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  failure.[N].error_code
    string    Error code displayed for an import failure.
  failure.[N].error_msg
    string    Error message displayed for an import failure.
  failure.[N].method
    string    API request method.
  failure.[N].path
    string    API request path.
  success.[N].action
    string    Import type.
     - update: Update the APIs in an existing API group.
     - create: Create APIs for a new API group.
  success.[N].id
    string    ID of an imported API.
  success.[N].method
    string    API request method.
  success.[N].path
    string    API request path.
  swagger.id
    string    Swagger file No.
  swagger.result
    string    Import result description.
  group_id
    string    API group ID.
  ignore.[N].method
    string    API request method.
  ignore.[N].path
    string    API request path.
```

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
    "result": "Success",
    "swagger_id": "412488ba965041f9838a5266a5f8e574"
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
