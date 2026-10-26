# UpdateCertStatus

Receive certificate update results from components

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /rest/unify-cert/component/cert/status`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output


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
