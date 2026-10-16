# DeleteCcspCluster

This API is used to delete a cryptographic service cluster, that is, to release all service instances in the cluster and the corresponding VSM cluster instances and delete cluster information.
> A cluster can be deleted only when it is not bound to any application, is in the **Running** state, and all instances in the cluster have been unsubscribed from. This operation cannot be undone. Exercise caution when performing this operation.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/dew/cpcs/cluster/{{cluster_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cryptographic service cluster ID.
```

## Examples

```bash
hcloud CPCS DeleteCcspCluster --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cluster_id
    string    Cluster ID.
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
  "job_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
