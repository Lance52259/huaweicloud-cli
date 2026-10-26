# ListDailyLog

Querying Events of a Specified EIP

- Service: AntiDDoS (AntiDDoS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/antiddos/{{floating_ip_id}}/logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AntiDDoS ListDailyLog/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AntiDDoS ListDailyLog/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AntiDDoS ListDailyLog/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
