# ExportApiDefinitionsV2

This API is used to export APIs in a specified API group. The content of the exported file complies with the Swagger standard. For details about the custom extended fields of APIG, see section "Importing and Exporting APIs" > "Extended Definition" in the API Gateway User Guide.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/openapi/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --oas_version
    optional    string    query    Open API version.
  --env_id
    required    string    body    ID of the environment in which APIs of a group have been published.
  --group_id
    required    string    body    API group ID.
  --apis.[N]
    optional    array<string>    body    IDs of the APIs to be exported.
  --define
    optional    string    body    Definition scope of the APIs to be exported:
    - spec: basic definitions, including only the frontend definitions.
    - proxy: full definitions, including the frontend and backend definitions.
    - all: extended definitions, including the frontend and backend definitions as well as request throttling policies, access control policies, and custom authorizers.
    - dev: development definitions, including the frontend and backend definitions of APIs that have not been published.
  --type
    optional    string    body    Format for exporting API definitions.
    - json
    - yaml
    - yml
  --version
    optional    string    body    Version number of the APIs after exporting. The default value is the current date and time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ExportApiDefinitionsV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ExportApiDefinitionsV2/v2 --skeleton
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
  },
  "query": {
    "oas_version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ExportApiDefinitionsV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
        Exported API definition file, which is encoded in binary mode.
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
