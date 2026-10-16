# NovaListServerActions

This API is used to query all historical operations on an ECS.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v2.1/{{project_id}}/servers/{{server_id}}/os-instance-actions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
```

## Examples

```bash
hcloud ECS NovaListServerActions --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instanceActions.[N].action
    string    Specifies the action.
    
    Options:
    
    create, delete, evacuate, restore, stop, start, reboot, rebuild, revertResize, confirmResize, detach_volume, attach_volume, attach_interface, detach_interface, lock, unlock, resize, migrate, pause, unpause, suspend, resume, rescue, unrescue, changePassword, shelve, unshelve, live-migration, live_migration_cancel, live_migration_force_complete, trigger_crash_dump, and extend_volume
  instanceActions.[N].instance_uuid
    string    Specifies the ECS ID in UUID format.
  instanceActions.[N].message
    string    Specifies the result status of the operation.
  instanceActions.[N].project_id
    string    Specifies the project ID.
  instanceActions.[N].request_id
    string    Specifies the request ID.
  instanceActions.[N].start_time
    string    Specifies the time when the action was started.
  instanceActions.[N].user_id
    string    Specifies the user ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instanceActions": [
    {
      "action": "resize",
      "instance_uuid": "e723eb40-f56e-40f9-8c8c-caa517fe06ba",
      "message": "Error",
      "project_id": "89655fe61c4c4a08b9f3e7f9095441b8",
      "request_id": "req-ee56c2b5-d33b-4749-ae83-09281dbbb716",
      "start_time": "2014-12-16T10:58:14.000000",
      "user_id": "752be40780484291a9cc7ae50fff3e6d"
    },
    {
      "action": "resize",
      "instance_uuid": "e723eb40-f56e-40f9-8c8c-caa517fe06ba",
      "message": "Error",
      "project_id": "89655fe61c4c4a08b9f3e7f9095441b8",
      "request_id": "req-23cfd57f-c58a-45cd-86a6-eab3e38f3753",
      "start_time": "2014-12-16T10:57:56.000000",
      "user_id": "752be40780484291a9cc7ae50fff3e6d"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
