# ShowHttpGeoIpRules

This API is used to query the geolocation access control rules.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/configuration/http/policies/{{policy_id}}/geoip-rule`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --policy_id
    required    string    path    Policy ID.
  --page
    optional    integer    query    Page number, which is required for pagination query.
  --pagesize
    optional    integer    query    Pagination query parameter. The number of records displayed on each page is specified by pagesize.
```

## Examples

```bash
hcloud EdgeSec ShowHttpGeoIpRules --cli-profile=profileName --policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of protection rules in a policy
  items.[N].id
    string    Rule ID
  items.[N].name
    string    Rule name
  items.[N].policyid
    string    ID of the policy to which the rule belongs
  items.[N].policy_name
    string    Name of the policy to which the rule belongs
  items.[N].timestamp
    integer    Time when a rule is created
  items.[N].description
    string    Rule description
  items.[N].status
    integer    Rule enabling status
  items.[N].geo_ip
    string    Geo-location
  items.[N].geo_tag_list.[N]
    array<string>    Geographical location list
  items.[N].white
    integer    Block/Allow/Record only
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "description": "string",
      "geo_ip": "string",
      "geo_tag_list": [
        "string"
      ],
      "id": "string",
      "name": "string",
      "policy_name": "string",
      "policyid": "string",
      "status": 0,
      "timestamp": 0,
      "white": 0
    }
  ],
  "total": 0
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
