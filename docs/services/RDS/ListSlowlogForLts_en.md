# ListSlowlogForLts

Query slow log data of the instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/slow-logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language. The default value is en-us.
  --instance_id
    required    string    path    pecifies the instance ID.
  --end_time
    required    string    body    End time. The format is yyyy-mm-ddThh:mm:ssZ.
    where T refers to the start of a certain time; Z indicates the time zone offset. For example, the Beijing time offset is displayed as + 0800.。
  --start_time
    required    string    body    Start date. The format is yyyy-mm-ddThh:mm:ssZ.
    where T refers to the start of a certain time; Z indicates the time zone offset. For example, the Beijing time offset is displayed as + 0800.
  --database
    optional    string    body    Indicates the database name.
  --limit
    optional    integer    body    Number of records on each page (query result). The value ranges from 1 to 100. If this parameter is left blank, the default value 10 is used.
  --line_num
    optional    string    body    Sequence number of a single log line. This parameter is not required for the first query and is required for subsequent pagination query. You can obtain the value from the last query result. line_num should be between start_time and end_time.
  --search_type
    optional    string    body    Search mode. The default value is forwards. This parameter is used together with line_num to search forward or backward from line_num.
  --type
    optional    string    body    Statement type. If this parameter is left blank, all statement types are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListSlowlogForLts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListSlowlogForLts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "database": "value",
    "end_time": "value",
    "limit": 1,
    "line_num": "value",
    "search_type": "value",
    "start_time": "value",
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListSlowlogForLts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "long_query_time": "1",
  "slow_log_list": [
    {
      "client_ip": "192.*.*.1",
      "count": "1",
      "database": "test_db",
      "line_num": "1595659490239433658",
      "lock_time": "0.00003 s",
      "query_sample": "INSERT INTO time_zone_name (Name, Time_zone_id) VALUES (N, @time_zone_id);",
      "rows_examined": "0",
      "rows_sent": "0",
      "start_time": "2018-08-06T10:41:14",
      "time": "1.04899 s",
      "type": "INSERT",
      "users": "root"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
