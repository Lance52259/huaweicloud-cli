# ShowLogicalProcesses

This API is used to query logical sessions.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/logical-processes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --keyword
    optional    string    query    Keyword filtered by the session result. It is a fuzzy match field and can contain a maximum of 255 characters.
  --limit
    optional    integer    query    Maximum number of records to be queried.
    
    Value range: 1 to 128 If the parameter value is not specified, 10 is used by default.
  --offset
    optional    integer    query    Index offset. The query starts from the next piece of data indexed by this parameter. The value is 0 by default. The value must be a positive integer.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM ShowLogicalProcesses --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ShowLogicalProcesses --skeleton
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
    "keyword": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDM ShowLogicalProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  logical_processes.[N].command
    string    Connection status. Generally, the value can be **sleep**, **query**, or **connect**.
  logical_processes.[N].db
    string    Database name
  logical_processes.[N].host
    string    IP address and port number
  logical_processes.[N].id
    string    Session ID
  logical_processes.[N].info
    string    SQL statement that is being executed
  logical_processes.[N].state
    string    Status of the SQL statement
  logical_processes.[N].time
    string    Duration of a connection, in seconds
  logical_processes.[N].user
    string    Current user
  total_count
    integer    Total number
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "logical_processes": [
    {
      "command": "Query",
      "db": "None",
      "host": "127.0.0.1:54486",
      "id": "4564224",
      "info": "show processlist",
      "state": "starting",
      "time": "0",
      "user": "drdsagent"
    }
  ],
  "total_count": 125
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
