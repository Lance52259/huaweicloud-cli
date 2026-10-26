# ListHotKeys

Query the historical hot key ranking list for a GeminiDB Redis instance. Supports filtering by QPS (qps) and traffic (traffic) dimensions, returning Top 1000 ranking. MAX aggregation is applied when the same key appears multiple times. Only GeminiDB Redis engine is supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/big-key-hot-key/hot-keys`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --end_at
    required    integer    query    End time (millisecond timestamp)
  --start_at
    required    integer    query    Start time (millisecond timestamp)
  --stat_type
    required    string    query    Statistics dimension. qps-by QPS, traffic-by traffic
  --asc
    optional    boolean    query    Ascending order, default false (descending)
  --db_id
    optional    string    query    Database ID filter
  --key_name
    optional    string    query    Key name filter (fuzzy match)
  --key_types
    optional    array<string>    query    Key type filter (multi-select). Values: string, hash, list, zset, set, stream, exhash
  --limit
    optional    integer    query    Page size, default 20, max 1000
  --offset
    optional    integer    query    Offset, default 0
  --sort_field
    optional    string    query    Sort field. qps/traffic_in/traffic_out, default qps
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListHotKeys --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListHotKeys --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "asc": true,
    "db_id": "value",
    "end_at": 1,
    "key_name": "value",
    "key_types": [
      "value1"
    ],
    "limit": 1,
    "offset": 1,
    "sort_field": "value",
    "start_at": 1,
    "stat_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListHotKeys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Whether the request is successful
  error_code
    string    Error code, empty when request succeeds
  error_msg
    string    Error description, empty when request succeeds
  data.total
    integer    Total record count
  data.key_list.[N].name
    string    Key name
  data.key_list.[N].type
    string    Key type. Values: string, hash, list, zset, set, stream, exhash
  data.key_list.[N].command
    string    Latest executed command
  data.key_list.[N].qps
    integer    QPS value
  data.key_list.[N].traffic_in
    integer    Inbound traffic (bytes/sec)
  data.key_list.[N].traffic_out
    integer    Outbound traffic (bytes/sec)
  data.key_list.[N].db_id
    string    DB ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "key_list": [
      {
        "command": "GET",
        "db_id": "0",
        "name": "user:session:123",
        "qps": 5000,
        "traffic_in": 1048576,
        "traffic_out": 2097152,
        "type": "string"
      }
    ],
    "total": 1000
  },
  "error_code": null,
  "error_msg": null,
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
