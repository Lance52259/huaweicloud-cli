# ListProcesses

This API is used to query instance sessions by database or user.
Only MySQL instances are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/processes`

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
  --db_user_id
    required    string    query    Database user ID, that is, ID of a connection established between the database account and the database. A database user ID is created by calling the API in 4.2.1 Registering a Database User.
  --database
    optional    string    query    Database
  --limit
    optional    integer    query    Number of records displayed on each page. The default value is **20** and the maximum value is **100**.
  --node_id
    optional    string    query    Node ID
  --offset
    optional    integer    query    Offset If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. **0**, indicating that the query starts from the first piece of data. The value cannot be a negative number.
  --user
    optional    string    query    User
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListProcesses --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListProcesses --skeleton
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
    "database": "value",
    "db_user_id": "value",
    "limit": 1,
    "node_id": "value",
    "offset": 1,
    "user": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  processes.[N].id
    string    Instance ID
  processes.[N].user
    string    User
  processes.[N].host
    string    Host
  processes.[N].database
    string    Database
  processes.[N].command
    string    Command
  processes.[N].time
    string    Session duration
  processes.[N].state
    string    Status
  processes.[N].sql
    string    SQL statement
  processes.[N].trx_executed_time
    string    Transaction duration
  count
    integer    Total records
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "processes": [
    {
      "command": "Daemon",
      "database": "--",
      "host": "localhost",
      "id": "1",
      "sql": "",
      "state": "Waiting on empty queue",
      "time": "4260107",
      "trx_executed_time": "0",
      "user": "event_scheduler"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
