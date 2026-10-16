# CreateTemp

This API is used to create a transaction.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    name
  --project_id
    required    integer    body    project_id
  --temp_type
    required    integer    body    temp_type
  --contents.[N]
    optional    array<object>    body    contents
  --description
    optional    string    body    description
```

## Examples

1. Run `hcloud CPTS CreateTemp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS CreateTemp --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "contents": [
      {}
    ],
    "description": "value",
    "name": "value",
    "project_id": 1,
    "temp_type": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPTS CreateTemp --cli-profile=profileName --cli-jsonInput=request.json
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
  "message": "success",
  "temp_info": {
    "contents": [],
    "description": "",
    "enable_pre": false,
    "for_loop_params": [],
    "id": 121242,
    "logic_controller": {
      "condition": null,
      "for_loop_params": null
    },
    "name": "transaction_test",
    "project_id": 208848,
    "temp_type": 0,
    "variables": null
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
