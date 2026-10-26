# ListPlaybookInstances

This API is used to query the playbook instance list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --limit
    required    integer    query    The maximum limit for a pagination query. The value starts from 1. The sum of limit and offset cannot exceed 10,000.
  --offset
    required    integer    query    Pagination query parameter. It specifies the start position of the query result. The value starts from 0. The sum of limit and offset cannot exceed 10,000.
  --dataclass_name
    optional    string    query    Data class name.
  --dataobject_name
    optional    string    query    Data object name.
  --date_type
    optional    string    query    Time type. **START**: search by start time. **END**: search by end time.
  --from_date
    optional    string    query    Start time of the query. The time format is yyyy-MM-dd'T'HH:mm:ss.SSS'Z'Z.
  --name
    optional    string    query    Instance name.
  --playbook_name
    optional    string    query    Playbook name.
  --status
    optional    string    query    Playbook instance status. (**RUNNING**: Running; **FINISHED**: Successful; **FAILED**: Failed; **RETRYING**: Retrying; **TERMINATING**: Terminating; **TERMINATED**: Terminated)
  --to_date
    optional    string    query    End time of the query. The time format is yyyy-MM-dd'T'HH:mm:ss.SSS'Z'Z.
  --trigger_type
    optional    string    query    Trigger type. **TIMER**: The playbook is triggered at a scheduled time; **EVENT**: The playbook is triggered by an event.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListPlaybookInstances/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListPlaybookInstances/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "dataclass_name": "value",
    "dataobject_name": "value",
    "date_type": "value",
    "from_date": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "playbook_name": "value",
    "status": "value",
    "to_date": "value",
    "trigger_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListPlaybookInstances/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  instances.[N].id
    string    Playbook instance ID.
  instances.[N].name
    string    Playbook instance name.
  instances.[N].project_id
    string    Project ID.
  instances.[N].playbook.id
    string    Playbook ID.
  instances.[N].playbook.version_id
    string    Playbook version ID.
  instances.[N].playbook.name
    string    Name.
  instances.[N].playbook.version
    string    Version.
  instances.[N].dataclass.id
    string    Data class ID.
  instances.[N].dataclass.name
    string    Data class name.
  instances.[N].dataobject.id
    string    Unique ID.
  instances.[N].dataobject.name
    string    Name.
  instances.[N].status
    string    Playbook instance status. (**RUNNING**: Running; **FINISHED**: Successful; **FAILED**: Failed; **RETRYING**: Retrying; **TERMINATING**: Terminating; **TERMINATED**: Terminated)
  instances.[N].trigger_type
    string    Trigger type. **TIMER**: The playbook is triggered at a scheduled time; **EVENT**: The playbook is triggered by an event.
  instances.[N].start_time
    string    Creation time.
  instances.[N].end_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 41,
  "instances": [
    {
      "dataclass": {
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "name": "Data class name."
      },
      "dataobject": {
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "name": "Data object name."
      },
      "end_time": "2021-01-30T23:00:00Z+0800",
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "name": "name",
      "playbook": {
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "name": "Playbook name.",
        "version": "v1.1.1",
        "version_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
      },
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "start_time": "2021-01-30T23:00:00Z+0800",
      "status": "TERMINATED",
      "trigger_type": "EVENT"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
