# BatchCreateClusterCn

After a cluster is created, the actual number of CNs required changes with service requirements. Therefore, the CN node management function enables users to dynamically adjust the number of CNs based on actual requirements.
- Other O&M operations are not allowed while adding or deleting CN nodes.
- Stop service operations while adding or deleting CN nodes. The operation is recommended during off-peak hours or when the service is interrupted.
- If a fault occurs and rollback fails when adding or deleting CN nodes, the user needs to log in to the backend for processing. For the handling procedure, see the "Cluster Usage > Adding or Deleting CN Rollback Failure" section in Troubleshooting.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/cns/batch-create`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Parameter Description**:
    Cluster ID. For details, see [Obtaining a Cluster ID](dws_02_00068.xml).
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --num
    required    integer    body    **Parameter Description**:
    Total number of CNs in the cluster after the batch CN addition task is complete. The number of CN nodes supported by the cluster is related to the current cluster version and the number of nodes. For the supported range, query "Querying Cluster CN Nodes". "min_num" indicates the minimum number supported, and "max_num" indicates the maximum number supported.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
```

## Examples

```bash
hcloud DWS BatchCreateClusterCn --cli-profile=profileName --project_id=value --cluster_id=value --num=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Parameter Description**:
    Batch add CN node task ID information.
    **Value Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "2c908185841339ce018414e9944b0020"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
