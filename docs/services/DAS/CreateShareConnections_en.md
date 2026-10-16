# CreateShareConnections

Setting a sharing link.
This API is used to add a sharing link.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/share`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --shared_conn_id
    required    string    body    Shared connection ID
  --users.[N].user_id
    required    string    body    User ID
  --users.[N].user_name
    required    string    body    Username
  --expired_time
    optional    string    body    Expiration time
  --timezone
    optional    string    body    Timezone
```

## Examples

1. Run `hcloud DAS CreateShareConnections --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CreateShareConnections --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "expired_time": "value",
    "shared_conn_id": "value",
    "timezone": "value",
    "users": [
      {
        "user_id": "value",
        "user_name": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CreateShareConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
