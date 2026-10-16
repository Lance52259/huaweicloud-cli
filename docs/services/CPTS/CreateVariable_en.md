# CreateVariable

This API is used to create a variable.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/variables/{{test_suite_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --test_suite_id
    required    integer    path    Test project ID.
  --[N].id
    required    integer    body    id
  --[N].is_quoted
    required    boolean    body    Reference status
  --[N].name
    required    string    body    name
  --[N].variable.[N]
    required    array<object>    body    variable
  --[N].variable_type
    required    integer    body    variable_type
```

## Examples

1. Run `hcloud CPTS CreateVariable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS CreateVariable --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "id": 1,
    "is_quoted": true,
    "name": "value",
    "variable": [
      {}
    ],
    "variable_type": 1
  },
  "path": {
    "project_id": "value",
    "test_suite_id": 1
  }
}
```

```bash
hcloud CPTS CreateVariable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "json": {
    "variable_id": 44245
  },
  "message": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
