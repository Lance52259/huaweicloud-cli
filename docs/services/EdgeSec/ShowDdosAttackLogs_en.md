# ShowDdosAttackLogs

This API is used to query DDoS attack logs.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/log/ddos-attack-logs`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --end_time
    required    integer    query    End time, which is a 13-digit timestamp
  --start_time
    required    integer    query    Start time, which is a 13-digit timestamp
  --enterprise_project_id
    optional    string    query    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS). The default value is 0.
  --limit
    optional    integer    query    Number of records on each page of the query list.
  --offset
    optional    integer    query    Query offset.
```

## Examples

1. Run `hcloud EdgeSec ShowDdosAttackLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec ShowDdosAttackLogs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "end_time": 1,
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "start_time": 1
  }
}
```

```bash
hcloud EdgeSec ShowDdosAttackLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  items
    array    Attack log details
  items.attack_time
    integer    DDoS attack time
  items.avg_bps
    integer    Average attack traffic bandwidth
  items.avg_pps
    integer    Peak attack traffic bandwidth
  items.max_bps
    integer    Average packet forwarding rate
  items.max_pps
    integer    Peak packet forwarding rate
  total
    integer    Number of attack logs
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "attack_time": 0,
      "avg_bps": 0,
      "avg_pps": 0,
      "max_bps": 0,
      "max_pps": 0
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
