# StopVpecp

This API is used to disable the VPC endpoint service.

- Service: CSS (CSS)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/clusters/{{cluster_id}}/vpcepservice/close`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster whose VPC endpoint you want to disable.
```

## Examples

```bash
hcloud CSS StopVpecp/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  action
    string    Operations. The fixed value is **deleteVpcepservice**, indicating that the VPC endpoint has been disabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action": "deleteVpcepservice"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
