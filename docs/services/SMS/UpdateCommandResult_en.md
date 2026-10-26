# UpdateCommandResult

This API is called by the Agent to send the execution result of a specified command to SMS.

- Service: SMS (SMS)
- API Version: v3
- Request: `POST /v3/sources/{{server_id}}/command_result`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMS UpdateCommandResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS UpdateCommandResult --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMS UpdateCommandResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
