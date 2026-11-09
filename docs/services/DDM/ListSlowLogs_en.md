# ListSlowLogs

This API is used to query the SQL statements that take a long time to execute on the DDM instance within a specified time range.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/slow-logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --end_date
    required    string    query    End time. The format is UNIX timestamp, in milliseconds.
    The interval between the start time and the end time must be no more than 7 days.
  --start_date
    required    string    query    Start time. The format is UNIX timestamp, in milliseconds.
  --limit
    optional    integer    query    Maximum records to be queried.
    
    The value ranges from 1 to 100.
    If the parameter value is not specified, 10 records are obtained by default.
  --offset
    optional    integer    query    Index offset.
    
    The query starts from the next piece of data indexed by this parameter. The value is 0 by default.
    The value must be a number but cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM ListSlowLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ListSlowLogs --skeleton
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
    "end_date": "value",
    "limit": 1,
    "offset": 1,
    "start_date": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDM ListSlowLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  slow_log_list.[N].database
    string    Name of the schema where the slow SQL statement is executed.
  slow_log_list.[N].host
    string    Client IP address. This IP address may involve personal data. Anonymizing the IP address data is recommended.
  slow_log_list.[N].log_time
    string    Time when the slow SQL statement starts to be executed. The format is yyyy-mm-ddThh:mm:ssZ.
  slow_log_list.[N].node_id
    string    Node ID.
  slow_log_list.[N].query_sample
    string    Syntax for executing the slow SQL statement.
  slow_log_list.[N].rows_examined
    string    Number of rows affected by the SQL statements that take a long time to execute.
  slow_log_list.[N].shards
    string    Names of physical shards in the schema.
  slow_log_list.[N].time
    string    Time for a SQL statement to execute, accurate to milliseconds.
  slow_log_list.[N].users
    string    Username of the DDM account for executing the slow SQL statement.
  total_record
    integer    Number of slow query logs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "slow_log_list": [
    {
      "database": "test1",
      "host": "192.168.16.18",
      "log_time": "2021-04-26T02:40:21",
      "node_id": "xxxxdf30140a4bc7b6ff1ad8ba37f0ceno09",
      "query_sample": "select id, sleep(3) from test",
      "rows_examined": "4",
      "shards": "test1_0000",
      "time": "12002",
      "users": "testddm"
    }
  ],
  "total_record": 2
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
