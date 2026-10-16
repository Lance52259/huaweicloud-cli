# ShowHealthNodeInfo

Query information about nodes that support health check

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /oc/fusioncare/check-nodes`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud ManageOneOCHCS ShowHealthNodeInfo --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "nodeInfo": [
    {
      "id": 1046,
      "nodeIp": "192.168.121.171",
      "nodeName": "MOC-OM-Global-Service02",
      "nodeType": "MO",
      "version": "6.3.RC1"
    },
    {
      "id": 1049,
      "nodeIp": "192.168.121.176",
      "nodeName": "MOC-Global-IAMService01",
      "nodeType": "IAM",
      "version": "6.3.RC1"
    },
    {
      "id": 1050,
      "nodeIp": "192.168.121.168",
      "nodeName": "Beta2-mo-Deploy01",
      "nodeType": "MO",
      "version": "6.3.RC1"
    }
  ],
  "version": "8.0.3"
}
```

## Common Error Codes

No built-in error code data for this service.
