# NovaShowServerConsoleLogs

This API is used to obtain ECS management console logs.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST 14 /v2.1/{{project_id}}/servers/{{server_id}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
  --os-getConsoleOutput.length
    required    integer    body    Specifies the number of request log rows. The value is greater than or equal to -1, which indicates that the output is not limited.
```

## Examples

```bash
hcloud ECS NovaShowServerConsoleLogs --cli-profile=profileName --project_id=value --server_id=value --os-getConsoleOutput.length=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  output
    string    Specifies the ECS console logs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "output": "FAKE CONSOLEOUTPUT\nANOTHER\nLAST LINE"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
