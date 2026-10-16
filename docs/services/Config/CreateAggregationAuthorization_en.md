# CreateAggregationAuthorization

This API is used to authorize a resource aggregator account to collect data from source accounts.

- Service: Config (Config)
- API Version: v1
- Request: `PUT /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregation-authorization`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --authorized_account_id
    required    string    body    Specifies the ID of the resource aggregator account to be authorized.
  --tags.[N].key
    optional    string    body    Tag key. A tag key can contain up to 128 Unicode characters and must complay with the character set specifications in section 3.1.
  --tags.[N].value
    optional    string    body    Tag value. A tag value can contain up to 255 Unicode characters and must comply with the character set specifications in section 3.2.
```

## Examples

1. Run `hcloud Config CreateAggregationAuthorization --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config CreateAggregationAuthorization --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "authorized_account_id": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud Config CreateAggregationAuthorization --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "aggregation_authorization_urn": "rms::e74e043fab784a45ad88f5ef6a4bcffc:aggregationAuthorization:fb51a91e798a4beb831c9be365aba4db",
  "authorized_account_id": "3fd23817bd85480e8dc4f520075de348",
  "created_at": "2020-01-18T02:49:12.465Z"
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
