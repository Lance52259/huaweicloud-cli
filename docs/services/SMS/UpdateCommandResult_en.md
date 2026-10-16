# UpdateCommandResult

This API is called by the Agent to send the execution result of a specified command to SMS.

- Service: SMS (SMS)
- API Version: v3
- Request: `POST /v3/sources/{{server_id}}/command_result`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --server_id
    required    string    path    The ID of the source server for which the Agent reports the command execution result to SMS.
  --command_name
    required    string    body    The command name. The value can be **START**, **STOP**, **DELETE**, **SYNC**, **UPLOAD_LOG**, or **RSET_LOG_ACL**.
  --result
    required    string    body    The command execution result.
    	 **success**: The command is executed successfully.
    	 **fail**: The command fails to be executed.
  --result_detail
    required    object    body    The command execution result in JSON format. This parameter is used only to save command execution results to the SMS database.
```

## Examples

1. Run `hcloud SMS UpdateCommandResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS UpdateCommandResult --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "command_name": "value",
    "result": "value",
    "result_detail": "value"
  },
  "path": {
    "server_id": "value"
  }
}
```

```bash
hcloud SMS UpdateCommandResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    Reporting command execution results to SMS succeeded.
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
