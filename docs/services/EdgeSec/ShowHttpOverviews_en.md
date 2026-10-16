# ShowHttpOverviews

This API is used to query top security information, including the attack domain name, attack source IP address, attack URL, attack source region, and protection type.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/stat/http/overviews/classification`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --from
    required    integer    query    Start time
  --to
    required    integer    query    End time
  --domain_name
    optional    string    query    Domain name.
  --enterprise_project_id
    optional    string    query    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS). The default value is 0.
  --top
    optional    integer    query    The first several results to query
```

## Examples

1. Run `hcloud EdgeSec ShowHttpOverviews --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec ShowHttpOverviews --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "domain_name": "value",
    "enterprise_project_id": "value",
    "from": 1,
    "to": 1,
    "top": 1
  }
}
```

```bash
hcloud EdgeSec ShowHttpOverviews --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  attack_type
    string    -
  attack_type.items
    array    AttackTypeItem details
  attack_type.items.key
    string    Attack type.
  attack_type.items.num
    integer    Quantity
  attack_type.total
    integer    Total number of AttackTypeItem
  domain
    string    -
  domain.items
    array    DomainItem details
  domain.items.key
    string    Domain name.
  domain.items.num
    integer    Quantity
  domain.items.web_tag
    string    Website name.
  domain.total
    integer    Total number of DomainItem
  geo
    string    -
  geo.items
    array    GeoItem details
  geo.items.key
    string    Attack source location.
  geo.items.num
    integer    Quantity
  geo.total
    integer    Total number of GeoItem
  ip
    string    -
  ip.items
    array    IpItem details
  ip.items.key
    string    IP address
  ip.items.num
    integer    Quantity
  ip.total
    integer    Total number of IpItem
  url
    string    -
  url.items
    array    UrlItem details
  url.items.host
    string    Domain name.
  url.items.key
    string    URL path
  url.items.num
    integer    Quantity
  url.total
    integer    Total number of UrlItem
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attack_type": {
    "items": [
      {
        "key": "string",
        "num": 0
      }
    ],
    "total": 0
  },
  "domain": {
    "items": [
      {
        "key": "string",
        "num": 0,
        "web_tag": "string"
      }
    ],
    "total": 0
  },
  "geo": {
    "items": [
      {
        "key": "string",
        "num": 0
      }
    ],
    "total": 0
  },
  "ip": {
    "items": [
      {
        "key": "string",
        "num": 0
      }
    ],
    "total": 0
  },
  "url": {
    "items": [
      {
        "host": "string",
        "key": "string",
        "num": 0
      }
    ],
    "total": 0
  }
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
