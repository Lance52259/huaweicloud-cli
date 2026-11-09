# ShowConfigurationAggregator

This API is used to query a specific resource aggregator.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/aggregators/{{aggregator_id}}`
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
```

## Examples

```bash
hcloud Config ShowConfigurationAggregator --cli-profile=profileName --aggregator_id=value --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  aggregator_name
    string    Specifies the resource aggregator name.
  aggregator_id
    string    Specifies the resource aggregator ID.
  aggregator_urn
    string    Specifies the resource aggregator identifier.
  aggregator_type
    string    Specifies the resource aggregator type.
  account_aggregation_sources.domain_ids.[N]
    array<string>    Specifies domain IDs.
  updated_at
    string    Specifies the time when the resource aggregator was updated.
  created_at
    string    Specifies the time when the resource aggregator was created.
  tags.[N].key
    string    Tag key. A tag key can contain up to 128 Unicode characters and must complay with the character set specifications in section 3.1.
  tags.[N].value
    string    Tag value. A tag value can contain up to 255 Unicode characters and must comply with the character set specifications in section 3.2.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account_aggregation_sources": {
    "domain_ids": [
      "3fd23817bd85480e8dc4f520075de348"
    ]
  },
  "aggregator_id": "2f0cc4991bac4940ae20a3630818589e",
  "aggregator_name": "example_aggregator",
  "aggregator_type": "ACCOUNT",
  "aggregator_urn": "rms::e74e043fab784a45ad88f5ef6a4bcffc:aggregationAggregator:2f0cc4991bac4940ae20a3630818589e",
  "created_at": "2020-01-18T02:49:12.465Z",
  "updated_at": "2020-01-18T02:49:12.465Z"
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
