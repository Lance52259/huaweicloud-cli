# ExportApiDefinitionsV2

This API is used to export API definition information in an API group. The exported file content must comply with the Swagger standard.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/openapi/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --group_id
    required    string    body    API group ID.
  --apis.[N]
    optional    array<string>    body    List of exported API IDs.
  --define
    optional    string    body    Definition scope of the export API:
     - spec: basic definition, including only the API frontend definition.
     - proxy: full definition, including the API frontend and backend definitions.
     - all: extended definition, including the API frontend and backend definitions, as well as extended definitions such as request throttle, access control, and customized authentication.
     - dev: development definition, including the frontend and backend definitions of APIs that are not published.
  --env_id
    optional    string    body    ID of the environment in which the API group was published.
  --type
    optional    string    body    Format of the exported API definition.
  --version
    optional    string    body    Version of the exported API definition. The default value is the current time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ExportApiDefinitionsV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ExportApiDefinitionsV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apis": [
      {}
    ],
    "define": "spec",
    "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
    "group_id": "aa35dd27fcb9475f8b1b19669ba60309",
    "type": "json",
    "version": "v1"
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
hcloud ROMA ExportApiDefinitionsV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
        -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2001",
  "error_msg": "The request parameters must be specified,parameterName:env_id. Please refer to the support documentation"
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
  "error_msg": "API group c77f5e81d9cb4424bf704ef2b0ac7600 does not exist"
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
