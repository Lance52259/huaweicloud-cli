# RunAggregateResourceQuery

This API is used to perform an advanced query on a specific aggregator.

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/domains/{{domain_id}}/aggregators/{{aggregator_id}}/run-query`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output

Successful response (HTTP 200) fields:

```text
  query_info.select_fields.[N]
    array<string>    Specifies the field name.
  results.[N]
    array<object>    Specifies the ResourceQL query result.
```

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
