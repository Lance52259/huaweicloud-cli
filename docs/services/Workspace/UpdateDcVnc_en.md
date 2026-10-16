# UpdateDcVnc

Updates site properties.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/sites/{{site_id}}/dc-vnc`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --site_id
    required    string    path    Site ID.
  --dc_vnc_ip
    required    string    body    - **default**: enabled
    - **close**: disabled
  --center_subnet_id
    optional    string    body    Subnet ID of the central AZ. This parameter is mandatory when **dc_vnc_ip** is set to **default** and the site is an edge site.
```

## Examples

```bash
hcloud Workspace UpdateDcVnc --cli-profile=profileName --project_id=value --site_id=value --dc_vnc_ip=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
