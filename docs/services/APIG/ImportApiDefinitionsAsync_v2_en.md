# ImportApiDefinitionsAsync

This API is used to import APIs. The content of the imported file must comply with the Swagger standard. For details about the custom extended fields of APIG, see section "Importing and Exporting APIs" > "Extended Definition" in the API Gateway User Guide.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/openapi/async-import`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --file_name
    required    file    formData    Request body in JSON or YAML format for importing APIs
  --api_mode
    optional    string    formData    Import mode.
    - merge: Retain the original API information if a conflict occurs.
    - override: Override the original API information if a conflict occurs.
  --extend_mode
    optional    string    formData    Import mode of extended information.
    - merge: Retain the original extended information if a conflict occurs.
    - override: Override the original extended information if a conflict occurs.
  --group_id
    optional    string    formData    API group ID. This parameter is required if is_create_group is set to false.
  --is_create_group
    optional    boolean    formData    Whether to create a group.
  --mock_mode
    optional    boolean    formData    Whether to enable the Mock backend.
  --simple_mode
    optional    boolean    formData    Whether to enable fast import.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ImportApiDefinitionsAsync/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ImportApiDefinitionsAsync/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ImportApiDefinitionsAsync/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  task_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "task_id": "d9ce8c9eede54b3f841ec324fe0bfdc2"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.3603",
  "error_msg": "The input data is too long"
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
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
