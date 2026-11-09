# ChangeApplicationConfiguration

This API is used to modify application configurations.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/cas/applications/{{application_id}}/configuration`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --application_id
    required    string    path    Application ID.
  --configuration.env.[N].name
    required    string    body    Name of the environment variable.
  --configuration.env.[N].value
    required    string    body    Value of the environment variable.
  --environment_id
    required    string    body    Environment ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ServiceStage ChangeApplicationConfiguration/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ServiceStage ChangeApplicationConfiguration/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "configuration": {
      "env": [
        {
          "name": "string",
          "value": "string"
        }
      ]
    },
    "environment_id": "string"
  },
  "path": {
    "application_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ServiceStage ChangeApplicationConfiguration/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  application_id
    string    Application ID.
  environment_id
    string    Environment ID.
  configuration.env.[N].name
    string    Name of the environment variable.
  configuration.env.[N].value
    string    Value of the environment variable.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application_id": "fdd7889d-eef8-4db1-befc-7037b02d949e",
  "configuration": {
    "env": [
      {
        "name": "app-env",
        "value": "env"
      }
    ]
  },
  "environment_id": "0fa75dfe-0d32-4bc1-848b-8008cf3f2567"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
