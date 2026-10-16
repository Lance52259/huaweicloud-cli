# ShowHttpGeoIpRules

This API is used to query the geolocation access control rules.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/configuration/http/policies/{{policy_id}}/geoip-rule`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  items
    array    Protection rule list
  items.description
    string    Rule description
  items.geo_ip
    string    Geo-location
  items.geo_tag_list
    array    Geographical location list
  items.id
    string    Rule ID
  items.name
    string    Rule name
  items.policy_name
    string    Name of the policy to which the rule belongs
  items.policyid
    string    ID of the policy to which the rule belongs
  items.status
    integer    Rule enabling status
  items.timestamp
    integer    Time when a rule is created
  items.white
    integer    Block/Allow/Record only
  total
    integer    Number of protection rules in a policy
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
