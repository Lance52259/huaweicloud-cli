# RegisterCloudServiceNodes

Register associations between cloud service nodes and monitoring templates,Only users under the op_service domain can use this interface.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /rest/mosmservice/v1/services/{{serviceId}}/node-monitors`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --serviceId
    required    string    path    Indicates the service ID, which can be obtained by calling the Querying Cloud Services API.
  --node-monitors.[N].hostIp
    required    string    body    Indicates the node IP address.
  --node-monitors.[N].monitorTemplateId
    required    string    body    Indicates the ID of the monitoring template.
  --node-monitors.[N].logConfig
    optional    string    body    Indicates the log template.
  --node-monitors.[N].macros.[N].macro
    optional    string    body    Indicates the variable name.
  --node-monitors.[N].macros.[N].value
    optional    string    body    Indicates the variable value.
```

## Examples

1. Run `hcloud ManageOneOCHCS RegisterCloudServiceNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS RegisterCloudServiceNodes --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "node-monitors": [
      {
        "hostIp": "value",
        "logConfig": "value",
        "macros": [
          {
            "macro": "value",
            "value": "value"
          }
        ],
        "monitorTemplateId": "value"
      }
    ]
  },
  "path": {
    "serviceId": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS RegisterCloudServiceNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "hostIp": "127.0.0.1",
    "monitorTemplateId": "os_template",
    "result": true
  }
]
```

## Common Error Codes

No built-in error code data for this service.
