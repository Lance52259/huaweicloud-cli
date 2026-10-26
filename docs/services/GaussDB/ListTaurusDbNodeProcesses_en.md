# ListTaurusDbNodeProcesses

This API is used to query user session threads on a TaurusDB node by page, similar to the **show processlist** command. Internal session threads are not returned.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/processes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --node_id
    required    string    path    **Definition**
    
    Node ID, which uniquely identifies a node.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **no07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --limit
    optional    integer    query    **Definition**
    
    Number of records to be queried.
    
    **Constraints**
    
    The value must be an integer and cannot be a negative number.
    
    **Range**
    
    1–100
    
    **Default Value**
    
    100
  --offset
    optional    integer    query    **Definition**
    
    Index offset. The query starts from the next piece of data indexed by this parameter.
    
    **Constraints**
    
    The value must be an integer and cannot be a negative number.
    
    **Range**
    
    ≥ 0
    
    **Default Value**
    
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ListTaurusDbNodeProcesses --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListTaurusDbNodeProcesses --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ListTaurusDbNodeProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  processes.[N].id
    integer    **Definition**
    
    ID of a user session thread.
  processes.[N].user
    string    **Definition**
    
    User who starts the session thread.
  processes.[N].host
    string    **Definition**
    
    Host and port that send requests.
  processes.[N].db
    string    **Definition**
    
    Name of the database that is being accessed.
  processes.[N].command
    string    **Definition**
    
    Command that is being executed.
  processes.[N].time
    integer    **Definition**
    
    How many seconds the user session thread remains in the current state.
  processes.[N].state
    string    **Definition**
    
    Status of the SQL statement that is being executed.
  processes.[N].info
    string    **Definition**
    
    Additional information, which is usually the statement that is being executed.
  total_count
    integer    **Definition**
    
    Total number of user session threads on a node.
    
    **Range**
    
    ≥ 0
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "processes": [
    {
      "command": "Query",
      "db": null,
      "host": "100.98.212.252:29285",
      "id": 2075425,
      "info": "select sleep(1000)",
      "state": "User sleep",
      "time": 103,
      "user": "root"
    },
    {
      "command": "Query",
      "db": null,
      "host": "100.98.212.252:29285",
      "id": 2075426,
      "info": "show processlist",
      "state": "User sleep",
      "time": 105,
      "user": "root"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
