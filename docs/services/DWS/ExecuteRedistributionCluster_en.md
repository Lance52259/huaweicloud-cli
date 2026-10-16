# ExecuteRedistributionCluster

This interface is used for data redistribution after cluster scale-out, evenly distributing old node data to the newly scaled-out nodes. After data "redistribution", the service response rate will be greatly improved.
The redistribution function is supported by DWS 2.0 clusters of version 8.1.1.200 and later.
The offline scheduled redistribution mode is no longer supported in version 8.2.0 and later.
The "Redistribution" function can be manually used only after scaling out, when the cluster task is in the "Pending Redistribution" state. This function is unavailable at other times.
During the scale-out phase, you can also select advanced configurations such as the redistribution mode. For details, see Setting Advanced Configurations.
The redistribution queue is sorted based on the relpage size of tables. To ensure the relpage size is correct, run the analyze operation on the tables to be redistributed before redistribution.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/redistribution`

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
  --parallel_jobs
    required    integer    body    **Parameter Description**:
    Redistribution concurrency.
    **Constraints**:
    N/A.
    **Value Range**:
    4~200
    **Default Value**:
    4
  --redis_mode
    required    string    body    **Parameter Description**:
    Redistribution mode
    **Constraints**:
    N/A.
    **Value Range**:
    online: Online redistribution;
    offline: Offline redistribution;
    **Default Value**:
    offline
```

## Examples

```bash
hcloud DWS ExecuteRedistributionCluster --cli-profile=profileName --project_id=value --cluster_id=value --parallel_jobs=1 --redis_mode=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    object    Empty response for successful requests.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
