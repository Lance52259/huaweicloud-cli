# DeleteNetwork

Delete a network based on the network ID.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `DELETE /rest/orchestration/v3.0/fcvpc/networks/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --region
    required    string    header    Indicates the region.
  --X-Language
    optional    string    header    Indicates a language information.
  --id
    required    string    path    Indicates the network ID.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
  --vpc_id
    required    string    query    Indicates the VPC ID.
```

## Examples

1. Run `hcloud ManageOneSCHCS DeleteNetwork --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS DeleteNetwork --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "id": "value"
  },
  "query": {
    "cloud_infra_id": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS DeleteNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
