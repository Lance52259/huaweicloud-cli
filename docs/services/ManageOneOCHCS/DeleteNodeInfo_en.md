# DeleteNodeInfo

Deleting a Card Associated Node,Only users under the op_service domain can use this interface.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `DELETE /rest/mosmservice/v1/node-info/operation`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ipAddress
    required    string    query    IP address of the system interface
```

## Examples

```bash
hcloud ManageOneOCHCS DeleteNodeInfo --cli-profile=profileName --ipAddress=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "isSuccess": "success",
  "message": "delete success"
}
```

## Common Error Codes

No built-in error code data for this service.
