# UpdateConfigurationAggregator

This API is used to update a resource aggregator.

- Service: Config (Config)
- API Version: v1
- Request: `PUT /v1/resource-manager/domains/{{domain_id}}/aggregators/{{aggregator_id}}`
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
  --aggregator_name
    required    string    body    Specifies the resource aggregator name.
  --aggregator_type
    required    string    body    Specifies the resource aggregator type, which can be **ACCOUNT** or **ORGANIZATION**.
  --account_aggregation_sources.domain_ids.[N]
    optional    array<string>    body    Specifies domain IDs.
  --tags.[N].key
    optional    string    body    Tag key. A tag key can contain up to 128 Unicode characters and must complay with the character set specifications in section 3.1.
  --tags.[N].value
    optional    string    body    Tag value. A tag value can contain up to 255 Unicode characters and must comply with the character set specifications in section 3.2.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config UpdateConfigurationAggregator --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config UpdateConfigurationAggregator --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "account_aggregation_sources": {
      "domain_ids": [
        {}
      ]
    },
    "aggregator_name": "string",
    "aggregator_type": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "aggregator_id": "value",
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config UpdateConfigurationAggregator --cli-profile=profileName --cli-jsonInput=request.json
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
