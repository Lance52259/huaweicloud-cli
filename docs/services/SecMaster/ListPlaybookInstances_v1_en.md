# ListPlaybookInstances

This API is used to query the playbook instance list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/instances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud SecMaster ListPlaybookInstances/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListPlaybookInstances/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud SecMaster ListPlaybookInstances/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
