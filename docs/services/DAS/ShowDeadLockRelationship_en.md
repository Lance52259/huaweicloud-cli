# ShowDeadLockRelationship

Show deadlock relationship

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/dead-lock/get-dead-lock-relationship`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --dead_lock_id
    required    string    query    Deadlock ID
  --end_time
    required    integer    query    End timestamp ms
  --start_time
    required    integer    query    Start timestamp ms
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowDeadLockRelationship --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowDeadLockRelationship --skeleton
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
    "dead_lock_id": "value",
    "end_time": 1,
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowDeadLockRelationship --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  process_list.[N].spid
    string    Service process ID
  process_list.[N].process_id
    string    Session ID
  process_list.[N].host_name
    string    Host name
  process_list.[N].login_name
    string    User name
  process_list.[N].log_used
    integer    Log space used by the task
  process_list.[N].sql
    string    SQL script
  resource_list.[N].lock_label
    string    Deadlock label (keylock, objectlock, ridlock, pagelock, compilelock)
  resource_list.[N].db_id
    string    Database ID
  resource_list.[N].db_name
    string    Database name
  resource_list.[N].index_name
    string    Index name (only displayed for keylock)
  resource_list.[N].associated_object_id
    string    Associated object ID
  resource_list.[N].object_name
    string    Object name, deadlock name
  resource_list.[N].lock_mode
    string    Lock mode
  resource_list.[N].owner_list.[N].process_id
    string    Session ID
  resource_list.[N].owner_list.[N].spid
    string    Service process ID
  resource_list.[N].owner_list.[N].lock_mode
    string    Lock mode
  resource_list.[N].waiter_list.[N].process_id
    string    Session ID
  resource_list.[N].waiter_list.[N].spid
    string    Service process ID
  resource_list.[N].waiter_list.[N].lock_mode
    string    Lock mode
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
