# UpdateCertStatus

Receive certificate update results from components

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /rest/unify-cert/component/cert/status`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --taskId
    required    string    body    The certificate updates the task ID
  --updateStatus
    required    string    body    Update the results
  --detail
    optional    string    body    When the update fails, the reason for the failure is described
```

## Examples

```bash
hcloud ManageOneOCHCS UpdateCertStatus --cli-profile=profileName --taskId=value --updateStatus=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errorMsg": "success",
  "resultCode": "00000000"
}
```

## Common Error Codes

No built-in error code data for this service.
