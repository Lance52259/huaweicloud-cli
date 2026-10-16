# RestartCluster

This API is used to restart nodes of all node types or the combination of some node types in the current cluster.

- Service: CSS (CSS)
- API Version: v2
- Request: `POST /v2.0/{{project_id}}/clusters/{{cluster_id}}/restart`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster you want to restart.
  --type
    required    string    body    Operation role. Value range:
    - node
    - role
  --value
    required    string    body    Operation parameter. Parameter description:
    - If the operation role is **node**, the value is the node ID. You can obtain the ID attribute in instances by referring to [Querying Cluster Details](ShowClusterDetail.xml).
    - If the operation role is **role**, the value is one or multiple node types (such as ess, ess-master, ess-client, and ess-cold).
```

## Examples

```bash
hcloud CSS RestartCluster/v2 --cli-profile=profileName --project_id=value --cluster_id=value --type=value --value=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
