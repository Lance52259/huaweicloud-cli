# CreateAssessTask

Create Application Assess Task.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/assess-tasks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --application_id
    required    string    body    application id
```

## Examples

```bash
hcloud COC CreateAssessTask --cli-profile=profileName --application_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    assess task id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "AST202411061622185988b79d2e96fda4f59923634df625569b8"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
