# UpdateConfigurationAggregator

This API is used to update a resource aggregator.

- Service: Config (Config)
- API Version: v1
- Request: `PUT /v1/resource-manager/domains/{{domain_id}}/aggregators/{{aggregator_id}}`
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
  --aggregator_name
    required    string    body    Specifies the resource aggregator name.
  --aggregator_type
    required    string    body    Specifies the resource aggregator type, which can be **ACCOUNT** or **ORGANIZATION**.
  --account_aggregation_sources.domain_ids.[N]
    optional    array<string>    body    Specifies the account list.
  --tags.[N].key
    optional    string    body    Tag key. A tag key can contain up to 128 Unicode characters and must complay with the character set specifications in section 3.1.
  --tags.[N].value
    optional    string    body    Tag value. A tag value can contain up to 255 Unicode characters and must comply with the character set specifications in section 3.2.
```

## Examples

1. Run `hcloud Config UpdateConfigurationAggregator --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config UpdateConfigurationAggregator --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "account_aggregation_sources": {
      "domain_ids": [
        {}
      ]
    },
    "aggregator_name": "value",
    "aggregator_type": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "aggregator_id": "value",
    "domain_id": "value"
  }
}
```

```bash
hcloud Config UpdateConfigurationAggregator --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account_aggregation_sources": {
    "domain_ids": [
      "3fd23817bd85480e8dc4f520075de348"
    ]
  },
  "aggregator_id": "7ca3447830bd49c9b630a99680eaf90f",
  "aggregator_name": "example_aggregator",
  "aggregator_type": "ACCOUNT",
  "aggregator_urn": "rms::e74e043fab784a45ad88f5ef6a4bcffc:aggregationAggregator:7ca3447830bd49c9b630a99680eaf90f",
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
