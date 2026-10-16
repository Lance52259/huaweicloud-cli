# UpdateCopyState

This API is used to update the migration status of a source server.
The request parameters are not verified and the update does not take effect if the source server is in the **unavailable**, **stopping**, **stopped**, **deleting**, **finished**, **clearing**, or **clearfailed** state.

- Service: SMS (SMS)
- API Version: v3
- Request: `PUT /v3/sources/{{source_id}}/changestate`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --source_id
    required    string    path    The ID of the source server in SMS.
  --copystate
    required    string    body    The source server status.
    **unavailable** (environment check failed)
    **waiting**
    **init** (initialization)
    **replicate**
    **syncing**
    **stopping**
    **stopped**
    **skipping**
    **deleting**
    **clearing** (clearing snapshot resources)
    **cleared** (snapshot resources cleared)
    **clearfailed** (snapshot resource clearing failed)
    **premigready** (migration drill ready)
    **premiging** (migration drill in progress)
    **premiged** (migration drill completed)
    **premigfailed** (migration drill failed)
    **cloning** (waiting for the clone to complete)
    **cutovering** (target server being launched)
    **finished** (target server launched)
    **error** (error occurred)
  --migrationcycle
    required    string    body    Migration period.
    **no_ready**: not ready.
    **ready_for_test**
    **testing**
    **tested**
    **cutovering**: starting the target server.
    **cutovered**: target server started.
    **checking**
    **setting**
    **replicating**
    **syncing**
```

## Examples

```bash
hcloud SMS UpdateCopyState --cli-profile=profileName --source_id=value --copystate=value --migrationcycle=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    The migration task status of a source server was updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
