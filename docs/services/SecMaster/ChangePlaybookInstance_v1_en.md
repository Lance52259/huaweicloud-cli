# ChangePlaybookInstance

Operating a Playbook Instance

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/instances/{{instance_id}}/operation`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Playbook instance ID.
  --workspace_id
    required    string    path    Workspace ID.
  --operation
    optional    string    body    Operation type. **RETRY** or **TERMINATE**
```

## Examples

```bash
hcloud SecMaster ChangePlaybookInstance/v1 --cli-profile=profileName --project_id=value --instance_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Playbook instance ID.
  name
    string    Playbook instance name.
  project_id
    string    Project ID.
  playbook.id
    string    Playbook ID.
  playbook.version_id
    string    Playbook version ID.
  playbook.name
    string    Name.
  playbook.version
    string    Version.
  dataclass.id
    string    Data class ID.
  dataclass.name
    string    Data class name.
  dataobject.id
    string    Unique ID.
  dataobject.name
    string    Name.
  status
    string    Playbook instance status. (**RUNNING**: Running; **FINISHED**: Successful; **FAILED**: Failed; **RETRYING**: Retrying; **TERMINATING**: Terminating; **TERMINATED**: Terminated)
  trigger_type
    string    Trigger type. **TIMER**: The playbook is triggered at a scheduled time; **EVENT**: The playbook is triggered by an event.
  start_time
    string    Creation time.
  end_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
