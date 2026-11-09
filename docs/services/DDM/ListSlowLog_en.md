# ListSlowLog

This API is used to query the SQL statements that take a long time to execute on the DDM instance within a specified time range.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/slowlog`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --curPage
    required    string    query    Which page the server starts returning items. The start value cannot be less than 0.
  --endDate
    required    string    query    End time in UTC, accurate to milliseconds The interval between the start time and the end time must be no more than 7 days.
  --perPage
    required    string    query    Number of records displayed on each page
  --startDate
    required    string    query    Start time in UTC, accurate to milliseconds
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM ListSlowLog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ListSlowLog --skeleton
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
    "curPage": "value",
    "endDate": "value",
    "perPage": "value",
    "startDate": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDM ListSlowLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  slowLogList.[N].database
    string    Name of the schema where the slow SQL statement is executed.
  slowLogList.[N].host
    string    Client IP address. This IP address may involve personal data. Anonymizing the IP address data is recommended.
  slowLogList.[N].logTime
    string    Time when the slow SQL statement starts to be executed.
  slowLogList.[N].querySample
    string    Syntax for executing the slow SQL statement.
  slowLogList.[N].rowsExamined
    string    Number of rows affected by the SQL statements that take a long time to execute.
  slowLogList.[N].shards
    string    Name of the physical shard in the schema.
  slowLogList.[N].time
    string    Time for a SQL statement to execute, accurate to milliseconds.
  slowLogList.[N].users
    string    Username of the DDM account for executing the slow SQL statement.
  totalRecord
    integer    Number of slow query logs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "slowLogList": [
    {
      "database": "test1",
      "host": "192.168.16.18",
      "logTime": "2021-04-26T02:40:21",
      "querySample": "select id, sleep(3) from test",
      "rowsExamined": "4",
      "shards": "test1_0000",
      "time": "12002",
      "users": "testddm"
    }
  ],
  "totalRecord": 2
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
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
