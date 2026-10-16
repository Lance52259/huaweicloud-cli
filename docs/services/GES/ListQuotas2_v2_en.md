# ListQuotas2

This API is used to query the tenant quotas.

- Service: GES (GES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/graphs/quotas`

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
hcloud GES ListQuotas2/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    Quota type
  quotas.resources.[N].available
    integer    Number of available graphs
  quotas.resources.[N].edge_volume
    integer    Number of available edges. The parameter value is valid only when type is graph.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "available": 10,
        "edge_volume": 7300,
        "type": "graph"
      },
      {
        "available": 100,
        "type": "backup"
      },
      {
        "available": 86,
        "type": "metadata"
      }
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.7006",
  "error_msg": "An internal error occurs in the underlying service of the graph engine."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
