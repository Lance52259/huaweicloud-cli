# ShowCommand

This API is called by the migration Agent on source servers to obtain commands from the SMS server.

- Service: SMS (SMS)
- API Version: v3
- Request: `GET /v3/sources/{{server_id}}/command`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --server_id
    required    string    path    The ID of the source server that the command is sent to.
```

## Examples

```bash
hcloud SMS ShowCommand --cli-profile=profileName --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  command_name
    string    The command name. The value can be **START**, **STOP**, **SKIP**, **PREMIGRATE**, **TASK_NOT_STARTED**, **TASK_HAS_STOPPED**, or **TASK_HAS_FINISHED**.
  command_param.task_id
    string    The task ID.
  command_param.bucket
    string    The bucket name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "command_name": "START",
  "command_param": {
    "task_id": "xxxxxxxxxxxxxxxxxxxxxxxx00000001"
  }
}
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
