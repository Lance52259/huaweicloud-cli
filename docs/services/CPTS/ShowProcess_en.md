# ShowProcess

This API is used to query the import progress.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/test-suites/upload/processes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CPTS ShowProcess --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "extend": null,
  "json": {
    "details": [
      {
        "cause": "",
        "id": 0,
        "name": "Project name",
        "status": 1
      }
    ],
    "process_status": 1
  },
  "message": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
