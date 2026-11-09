# ShowApplicationConfiguration

This API is used to obtain application configurations.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cas/applications/{{application_id}}/configuration`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --application_id
    required    string    path    Application ID.
  --environment_id
    optional    string    query    Environment ID. If this parameter is not specified, all environments are queried.
```

## Examples

```bash
hcloud ServiceStage ShowApplicationConfiguration/v2 --cli-profile=profileName --project_id=value --application_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  configuration.[N].application_id
    string    Application ID.
  configuration.[N].environment_id
    string    Environment ID.
  configuration.[N].configuration.env.[N].name
    string    Name of the environment variable.
  configuration.[N].configuration.env.[N].value
    string    Value of the environment variable.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configuration": [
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
  ]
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
