# CreateAggregationAuthorization

This API is used to authorize a resource aggregator account to collect data from source accounts.

- Service: RMS (RMS)
- API Version: v1
- Request: `PUT /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregation-authorization`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --authorized_account_id
    required    string    body    Specifies the ID of the resource aggregator account to be authorized.
```

## Examples

```bash
hcloud RMS CreateAggregationAuthorization --cli-profile=profileName --domain_id=value --authorized_account_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  aggregation_authorization_urn
    string    Specifies the authorization identifier of the resource aggregator account.
  authorized_account_id
    string    Specifies the ID of the authorized resource aggregator account.
  created_at
    string    Specifies the time when the resource aggregator account was authorized.
```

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
