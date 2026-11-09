# ListAggregationAuthorizations

This API is used to query authorized resource aggregator accounts.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregation-authorization`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --account_id
    optional    string    query    Specifies the ID of the authorized resource aggregator account.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ListAggregationAuthorizations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ListAggregationAuthorizations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "account_id": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ListAggregationAuthorizations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  aggregation_authorizations.[N].aggregation_authorization_urn
    string    Specifies the authorization identifier of the resource aggregator account.
  aggregation_authorizations.[N].authorized_account_id
    string    Specifies the ID of the authorized resource aggregator account.
  aggregation_authorizations.[N].created_at
    string    Specifies the time when the resource aggregator account was authorized.
  aggregation_authorizations.[N].tags.[N].key
    string    Tag key. A tag key can contain up to 128 Unicode characters and must complay with the character set specifications in section 3.1.
  aggregation_authorizations.[N].tags.[N].value
    string    Tag value. A tag value can contain up to 255 Unicode characters and must comply with the character set specifications in section 3.2.
  page_info.current_count
    integer    Specifies the resource quantity on the current page.
  page_info.next_marker
    string    Specifies the marker value of the next page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "aggregation_authorizations": [
    {
      "aggregation_authorization_urn": "rms::e74e043fab784a45ad88f5ef6a4bcffc:aggregationAuthorization:fb51a91e798a4beb831c9be365aba4db",
      "authorized_account_id": "3fd23817bd85480e8dc4f520075de348",
      "created_at": "2022-12-15T07:50:01.575Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "CAESIDdjYTM0NDc4MzBiZDQ5YzliNjMwYTk5NjgwZWFmOTBmGgQ-0aw3"
  }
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
