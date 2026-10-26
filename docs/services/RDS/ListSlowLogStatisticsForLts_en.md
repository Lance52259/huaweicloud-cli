# ListSlowLogStatisticsForLts

Query the statistics of slow DB instance logs.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3.1/{{project_id}}/instances/{{instance_id}}/slow-logs/statistics`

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
    required    string    path    Specifies the instance ID.
  --end_time
    required    string    body    End time. The format is yyyy-mm-ddThh:mm:ssZ.
    where T refers to the start of a certain time; Z indicates the time zone offset. For example, the Beijing time offset is displayed as + 0800.。
  --start_time
    required    string    body    Start date. The format is yyyy-mm-ddThh:mm:ssZ.
    where T refers to the start of a certain time; Z indicates the time zone offset. For example, the Beijing time offset is displayed as + 0800.。
  --database
    optional    string    body    Indicates the database name.
  --limit
    optional    integer    body    Number of records on each page (query result). The value ranges from 1 to 100. If this parameter is left blank, the default value 10 is used.
  --offset
    optional    integer    body    Index position and offset. The default value is 0, indicating that the query starts from the first record.
  --order
    optional    string    body    Sorting order. The default value is desc.
  --sort
    optional    string    body    Specifies the sorting field. 'executeTime' indicates that tasks are sorted by execution time in descending order. If the field is left blank or another value is transferred, the tasks are sorted by execution times in descending order.
  --type
    optional    string    body    Statement type. If this parameter is left blank, all statement types are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListSlowLogStatisticsForLts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListSlowLogStatisticsForLts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "database": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort": "value",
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
hcloud RDS ListSlowLogStatisticsForLts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "slow_log_list": [
    {
      "client_ip": "100.*.*.247",
      "count": "9 (100.00%)",
      "database": "test_db",
      "lock_time": "0.00000 s",
      "query_sample": "SELECT sleep(N) LIMIT N, N;",
      "rows_examined": 0,
      "rows_sent": 1,
      "time": "3.00018 s",
      "type": "SELECT",
      "users": "root"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
