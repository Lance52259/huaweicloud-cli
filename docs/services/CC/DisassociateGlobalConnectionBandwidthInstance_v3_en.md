# DisassociateGlobalConnectionBandwidthInstance

This API is used to unbind a global connection bandwidth from an instance.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/gcb/gcbandwidths/{{id}}/disassociate-instance`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --id
    required    string    path    Instance ID.
  --gcbandwidths.[N].project_id
    required    string    body    Project ID of the region where the instance is located.
  --gcbandwidths.[N].resource_id
    required    string    body    Instance ID. The ID can contain 1 to 36 characters, including letters, digits, underscores (_), and hyphens (-).
  --gcbandwidths.[N].resource_type
    required    string    body    Instance type.
  --gcbandwidths.[N].region_id
    optional    string    body    Region where the instance is located. If this parameter is left blank, the default value is **global**.
```

## Examples

1. Run `hcloud CC DisassociateGlobalConnectionBandwidthInstance/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC DisassociateGlobalConnectionBandwidthInstance/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "gcbandwidths": [
      {
        "project_id": "value",
        "region_id": "value",
        "resource_id": "value",
        "resource_type": "value"
      }
    ]
  },
  "path": {
    "domain_id": "value",
    "id": "value"
  }
}
```

```bash
hcloud CC DisassociateGlobalConnectionBandwidthInstance/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "gcbandwidths": [
    {
      "message": "",
      "project_id": "XXX",
      "region_id": "global",
      "resource_id": "37289f8a-8fd2-4eff-a6c4-f3b94bdbb1bc",
      "resource_type": "GEIP",
      "result": "success"
    }
  ],
  "request_id": "1b90e4762e3090961a30ca3a712dc0ed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
