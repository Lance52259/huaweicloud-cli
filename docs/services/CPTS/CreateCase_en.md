# CreateCase

This API is used to create a case.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/task-cases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    name
  --task_id
    required    integer    body    task_id
  --type
    required    integer    body    Type (**0**: common case; **1**: video stream case; **2**: preset case).
```

## Examples

```bash
hcloud CPTS CreateCase --cli-profile=profileName --project_id=value --name=value --task_id=1 --type=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "json": {
    "task_case_id": 213142
  },
  "message": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
