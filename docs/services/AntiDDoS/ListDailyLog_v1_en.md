# ListDailyLog

Querying Events of a Specified EIP

- Service: AntiDDoS (AntiDDoS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/antiddos/{{floating_ip_id}}/logs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --floating_ip_id
    required    string    path    ID corresponding to the EIP of a user
  --ip
    optional    string    query    IP address
  --limit
    optional    string    query    Limit of number of returned results or the maximum number of returned results of a query.
  --offset
    optional    string    query    Offset. This parameter is valid only when used together with the limit parameter.
  --sort_dir
    optional    string    query    Possible values: 
    - desc: indicates that query results are given and sorted by time in descending order. 
    - asc: indicates that query results are given and sorted by time in ascending order.
    Default is desc
```

## Examples

1. Run `hcloud AntiDDoS ListDailyLog/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AntiDDoS ListDailyLog/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "floating_ip_id": "value",
    "project_id": "value"
  },
  "query": {
    "ip": "value",
    "limit": "value",
    "offset": "value",
    "sort_dir": "value"
  }
}
```

```bash
hcloud AntiDDoS ListDailyLog/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    total count
  logs.[N].start_time
    integer    Start time
  logs.[N].end_time
    integer    End time
  logs.[N].status
    integer    Defense status,possible values:
    - 1:packetcleaning
    - 2:packetdropping
  logs.[N].trigger_bps
    integer    Traffic at the triggering point
  logs.[N].trigger_pps
    integer    Packet rate at the triggering point
  logs.[N].trigger_http_pps
    integer    HTTP request rate at the triggering point
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "logs": [],
  "total": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
