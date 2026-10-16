# ShowHttpStatistics

This API is used to query website request statistics.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/stat/http/overviews/statistics`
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
```

## Examples

1. Run `hcloud EdgeSec ShowHttpStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec ShowHttpStatistics --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "domain_name": "value",
    "enterprise_project_id": "value",
    "from": 1,
    "to": 1
  }
}
```

```bash
hcloud EdgeSec ShowHttpStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  attack_category
    string    Attack type.
  stat_num
    integer    Statistical quantity.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "attack_category": "PRECISE",
    "stat_num": 100
  },
  {
    "attack_category": "CC",
    "stat_num": 100
  },
  {
    "attack_category": "CRAWLER",
    "stat_num": 100
  },
  {
    "attack_category": "WEB_ATTACK",
    "stat_num": 100
  },
  {
    "attack_category": "ATTACK",
    "stat_num": 100
  }
]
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
