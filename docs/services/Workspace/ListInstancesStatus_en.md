# ListInstancesStatus

Queries desktop login statuses.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/connections/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud Workspace ListInstancesStatus --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  statics.[N].static_name
    string    Statistical object name (VM group name or desktop group name).
  statics.[N].running_num
    integer    Number of active desktops (running, starting, failover, or migrating).
  statics.[N].stop_num
    integer    Number of stopped desktops (stopping and stopped).
  statics.[N].hibernate_num
    integer    Number of hibernated desktops (hibernating and hibernated).
  statics.[N].other_num
    integer    Desktops in other statuses, such as unknown, deletion failed, and deleting.
  statics.[N].attached_num
    integer    Number of assigned desktops.
  statics.[N].unattached_num
    integer    Number of desktops not assigned.
  statics.[N].cannot_attach_num
    integer    Number of desktops that cannot be assigned (assignment failed, unassignment failed, and unassigned).
  statics.[N].in_process_num
    integer    Number of desktops being assigned or unassigned.
  statics.[N].in_use_num
    integer    Number of desktops in use.
  statics.[N].unregistered_num
    integer    Number of unregistered desktops.
  statics.[N].ready_num
    integer    Number of idle desktops.
  statics.[N].disconnected_num
    integer    Number of disconnected desktops.
  statics.[N].unknown_num
    integer    Number of unknown desktops.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "statics": [
    {
      "attached_num": 2147483647,
      "cannot_attach_num": 2147483647,
      "disconnected_num": 2147483647,
      "hibernate_num": 2147483647,
      "in_process_num": 2147483647,
      "in_use_num": 2147483647,
      "other_num": 2147483647,
      "ready_num": 2147483647,
      "running_num": 2147483647,
      "static_name": "string",
      "stop_num": 2147483647,
      "unattached_num": 2147483647,
      "unknown_num": 2147483647,
      "unregistered_num": 2147483647
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
