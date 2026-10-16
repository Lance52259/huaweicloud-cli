# UpdateDefaultTopic

This API is used to modify general alarm notification settings, such as the associated project ID, notification topic, and notification status (0: notification disabled; 1: notification enabled).

- Service: DSC (DSC)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/sdg/smn/topic`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    body    DSC alarm topic ID (Not Simple Message Notification topic ID)
  --topic_urn
    required    string    body    Unique resource identifier of an SMN topic
  --project_id
    optional    string    body    Project ID
  --status
    optional    integer    body    Alarm notification status
```

## Examples

```bash
hcloud DSC UpdateDefaultTopic --cli-profile=profileName --project_id=value --id=value --topic_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  msg
    string    Returned message
  status
    string    Return status, for example, '200', '400'.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "msg": "xxxx",
  "status": "RESPONSE_SUCCESS"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
