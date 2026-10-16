# ListCapacityMessageSetting

Query tenant capacity notification settings.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /devreposerver/v5/capacity-notice/settings`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CodeArtsArtifact ListCapacityMessageSetting --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Request status.
    **Range**
    **success**: The request is successful.
    **error**: The request fails.
  trace_id
    string    **Definition**
    Request ID, which uniquely identifies the current request.
    **Range**
    A string of digits and hyphens (-).
  result.capacity_threshold
    integer    **Definition**
    Capacity threshold.
    **Range**
    N/A.
  result.message_type
    integer    **Definition**
    Message type.
    **Range**
    N/A.
  result.is_mail_enabled
    integer    **Definition**
    Email enabled or not.
    **Range**
    N/A.
  result.is_sms_enabled
    integer    **Definition**
    SMS messages enabled or not.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "capacity_threshold": 0,
    "is_mail_enabled": 0,
    "is_sms_enabled": 0,
    "message_type": 0
  },
  "status": "success",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
