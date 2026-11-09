# ListSlowLogs

This API is used to query the latest 2000 database slow query logs.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/slowlog`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --end_date
    required    string    query    End time in the "yyyy-mm-ddThh:mm:ssZ" format.
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800. Only slow query logs generated within the last month can be queried.
  --start_date
    required    string    query    Start time in the "yyyy-mm-ddThh:mm:ssZ" format.
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
  --limit
    optional    integer    query    Number of records to be queried. The value ranges from 1 (inclusive) to 100 (inclusive).
    The sum of values of limit and offset must be less than or equal to 2000.
  --node_id
    optional    string    query    Node ID. If this parameter is left blank, all nodes of the instance are queried.
    For details about the value, see "id" in table nodes field data structure description in "ListInstances".
  --offset
    optional    integer    query    Index offset. Its value range is [0, 1999].
    If offset is set to N, the resource query starts from the N+1 piece of data. The value is 0 by default, indicating that the query starts from the first piece of data. The value must be a positive number.
  --type
    optional    string    query    Statement type. If this parameter is left empty, all statement types are queried. You can also specify the following log type:
    - SELECT
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ListSlowLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListSlowLogs --skeleton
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
    "node_id": "value",
    "offset": 1,
    "start_date": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ListSlowLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  slow_log_list.[N].database
    string    Indicates the database which the slow log belongs to.
  slow_log_list.[N].query_sample
    string    Indicates the execution syntax.
  slow_log_list.[N].start_time
    string    ndicates the time in the UTC format.
  slow_log_list.[N].time
    string    Indicates the execution time.
  slow_log_list.[N].type
    string    Indicates the statement type.
  total_record
    integer    Indicates the total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "slow_log_list": [
    {
      "database": "cassandra",
      "query_sample": "SELECT * FROM cassandra.sz_user_hw LIMIT 100;",
      "start_time": "2020-11-15T22:49:38.643000Z",
      "time": "101 ms",
      "type": "SELECT"
    }
  ],
  "total_record": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
