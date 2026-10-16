# ExpandInstanceStorage

As the customer's service grows, disk space is often the first resource bottleneck. When other resources are still sufficient, disk scale-out can quickly alleviate the storage resource bottleneck. The operation does not require suspending services and does not waste resources such as CPU and memory.  
 **Constraints**:
The disk scale-out function is supported only by version 8.1.1.203 and later, and the cluster creation specification must be of the cloud data warehouse SSD disk or real-time data warehouse type.  
In the pay-per-use + discount package consumption mode, the storage exceeding the discount package after scale-out will be charged on a pay-per-use basis.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/expand-instance-storage`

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
  --new_size
    required    integer    body    **Parameter Description**:
    
     Effective storage capacity per node after disk scale-out (GB/node).
    
     The capacity must be greater than the current effective capacity per node, less than or equal to the maximum capacity per node supported by the cluster flavor, and the scale-out capacity must be a multiple of the step size supported by the flavor.
     Cluster flavor configuration details can be queried through [Cluster Flavor Details](ShowClusterFlavor.xml). 
    
     **Constraints**:  
     N/A. 
     **Value Range**:
    
     N/A. 
     **Default Value**:
    
     N/A.
```

## Examples

```bash
hcloud DWS ExpandInstanceStorage --cli-profile=profileName --project_id=value --cluster_id=value --new_size=1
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
