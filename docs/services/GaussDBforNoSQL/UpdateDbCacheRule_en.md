# UpdateDbCacheRule

This API is used to modify a memory acceleration rule.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/dbcache/rule`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dbcache_rule_id
    required    string    body    **Definition**
    ID of a memory acceleration rule
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --value_columns.[N]
    required    array<string>    body    **Definition**
    Columns used by mapped values
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --ttl
    optional    string    body    **Definition**
    Lifetime of a key (unit: ms)
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    2592000000: 30 days
  --value_separator
    optional    string    body    **Definition**
    Value separator of a mapping
    **Constraints**
    Only one character is allowed.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud GaussDBforNoSQL UpdateDbCacheRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL UpdateDbCacheRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "dbcache_rule_id": "value",
    "ttl": "value",
    "value_columns": [
      {}
    ],
    "value_separator": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL UpdateDbCacheRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
