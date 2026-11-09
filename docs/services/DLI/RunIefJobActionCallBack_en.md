# RunIefJobActionCallBack

This API is used to process the action callback information of an IEF Flink job.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1/{{project_id}}/edgesrv/messages`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --message_id
    required    string    body    Message ID.
  --state.phase
    optional    string    body    -
  --state.reason
    optional    string    body    -
```

## Examples

```bash
hcloud DLI RunIefJobActionCallBack --cli-profile=profileName --project_id=value --message_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": "true",
  "message": "The action of the Flink edge job is called back."
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.28204",
  "error_msg": "Failed to call back the action of the Flink edge job."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
