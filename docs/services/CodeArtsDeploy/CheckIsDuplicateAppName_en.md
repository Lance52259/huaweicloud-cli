# CheckIsDuplicateAppName

This API is used to check whether an application with the same name exists in a project.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v1/applications/exist`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --name
    required    string    query    Application name
  --project_id
    required    string    query    Project ID
```

## Examples

```bash
hcloud CodeArtsDeploy CheckIsDuplicateAppName --cli-profile=profileName --name=value --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    boolean    Whether an application with the same name exists in the project.
  status
    string    Request success or failure status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": false,
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
