# DeleteAutoScalingPolicy

This API is used to delete an auto scaling policy.

- Service: MRS (MRS)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/autoscaling-policy/{{cluster_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --node_group_name
    required    string    body    Node group name. If **resource_pool_name** is set to **default**, the auto policies are deleted by node group. If **resource_pool_name** is not set to **default**, policies of the resource pool corresponding to the node group are deleted.
  --resource_pool_name
    required    string    body    Name of a resource pool. If the cluster version does not support auto scaling for a specified resource pool, set this parameter to **default**. If this parameter is not **default**, the auto scaling policy of the specified resource pool is deleted.
```

## Examples

```bash
hcloud MRS DeleteAutoScalingPolicy/v2 --cli-profile=profileName --project_id=value --cluster_id=value --node_group_name=value --resource_pool_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
