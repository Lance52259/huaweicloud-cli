# DisassociateVip

This is available only for the consumer cloud.

- Service: VPC (VPC)
- API Version: v2
- Request: `DELETE /v1/{{project_id}}/vport/{{port_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --port_id
    required    string    path    Only virtual IP address IDs are allowed.
  --id
    required    string    body    Port ID. IPv6 is supported.
```

## Examples

```bash
hcloud VPC DisassociateVip/v2 --cli-profile=profileName --project_id=value --port_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
