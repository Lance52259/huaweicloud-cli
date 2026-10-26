# ExportSlowSqlTrendDetails

After this function is enabled, the slow SQL trend list is exported. Free instance only supports viewing data within the last hour. The maximum query interval is one day.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/slow-sql-trend`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type
  --instance_id
    required    string    path    Instance ID
  --datastore_type
    required    string    query    Database type. MySQL and GaussDB(for MySQL) are supported.
  --end_at
    required    integer    query    End time, which is in the format of unix_timestamp. The unit is millisecond.
  --start_at
    required    integer    query    Start time, which is in the format of unix_timestamp. The unit is millisecond.
  --limit
    optional    integer    query    Number of records displayed on each page. The default value is **20** and the maximum value is **100**.
  --node_id
    optional    string    query    Node ID
  --offset
    optional    integer    query    Offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. **0**, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ExportSlowSqlTrendDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ExportSlowSqlTrendDetails --skeleton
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
    "datastore_type": "value",
    "end_at": 1,
    "limit": 1,
    "node_id": "value",
    "offset": 1,
    "start_at": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ExportSlowSqlTrendDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  slow_sql_trend_items.[N].timestamp
    integer    Millisecond timestamp. Indicates that the time range for collecting statistics is from **timestamp** to **timestamp** + **interval_millis**.
  slow_sql_trend_items.[N].slow_log_count
    integer    Number of slow SQL statements.
  interval_millis
    integer    Interval between two time points in the list The interval is 1 minute in three hour, 5 minutes from three hour to six hours, 30 minutes from six hours to twelve hours, and 1 hour over 12 hours. The unit is millisecond.
  total_count
    integer    Total Trend Data.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "interval_millis": 3600000,
  "slow_sql_trend_items": [
    {
      "slow_log_count": 10,
      "timestamp": 1719900000000
    },
    {
      "slow_log_count": 11,
      "timestamp": 1719903600000
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
