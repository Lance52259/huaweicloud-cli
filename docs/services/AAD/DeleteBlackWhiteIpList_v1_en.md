# DeleteBlackWhiteIpList

Deleting Black And White Ip List

- Service: AAD (AAD)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/aad/external/bwlist`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    body    instance id
  --ips.[N]
    required    array<string>    body    the list of ips
  --type
    required    string    body    type
```

## Examples

1. Run `hcloud AAD DeleteBlackWhiteIpList/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AAD DeleteBlackWhiteIpList/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_id": "value",
    "ips": [
      {}
    ],
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AAD DeleteBlackWhiteIpList/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
