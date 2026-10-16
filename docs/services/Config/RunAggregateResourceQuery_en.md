# RunAggregateResourceQuery

This API is used to perform an advanced query on a specific aggregator.

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/domains/{{domain_id}}/aggregators/{{aggregator_id}}/run-query`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --aggregator_id
    required    string    path    Specifies the resource aggregator ID.
  --domain_id
    required    string    path    Specifies the domain ID.
  --expression
    required    string    body    Specifies the ResourceQL expression.
```

## Examples

```bash
hcloud Config RunAggregateResourceQuery --cli-profile=profileName --aggregator_id=value --domain_id=value --expression=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "query_info": {
    "select_fields": [
      "id"
    ]
  },
  "results": [
    {
      "id": "91252cc9-bfd9-0709-0912-56b397e0ba3f"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
