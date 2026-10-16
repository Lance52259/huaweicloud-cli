# SwitchClusterTags

Enable or disable the default tag of an existing cluster. After this function is enabled, nodes in the cluster are added with the default cluster tag.

- Service: MRS (MRS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/tags/switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --action
    required    string    body    操作类型，支持创建和删除
```

## Examples

```bash
hcloud MRS SwitchClusterTags/v2 --cli-profile=profileName --project_id=value --cluster_id=value --action=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "MRS.00000000",
  "error_msg": "Insufficient tag quota."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
