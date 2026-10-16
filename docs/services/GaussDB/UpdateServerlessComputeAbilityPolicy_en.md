# UpdateServerlessComputeAbilityPolicy

This API is used to configure a serverless compute policy.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3.1/{{project_id}}/instances/{{instance_id}}/serverless/policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --max_vcpus
    required    string    body    **Definition**
    
    Maximum number of vCPUs for a single node.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    ≥ 4. The value range can be obtained from the API [Querying Database Specifications](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlFlavors.html).
    
    **Default Value**
    
    N/A
  --min_vcpus
    required    string    body    **Definition**
    
    Minimum number of vCPUs for a single node.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value range can be obtained from the API [Querying Database Specifications](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlFlavors.html).
    
    **Default Value**
    
    N/A
  --max_readonly_node_count
    optional    integer    body    **Definition**
    
    Maximum number of read replicas.
    
    **Constraints**
    
    This parameter is only valid and mandatory when the function for adding or deleting read replicas is enabled.
    
    **Range**
    
    2–7
    
    **Default Value**
    
    N/A
  --min_readonly_node_count
    optional    integer    body    **Definition**
    
    Maximum number of read replicas.
    
    **Constraints**
    
    This parameter is only valid and mandatory when the function for adding or deleting read replicas is enabled.
    
    **Range**
    
    1–6
    
    **Default Value**
    
    N/A
  --need_update_nodes_compute_ability
    optional    boolean    body    **Definition**
    
    Whether to synchronize the current compute of nodes below the minimum compute to the minimum compute when you change the compute range.
    
    **Constraints**
    
    N/A
    
    **Range**
    - **true**: The node compute is synchronized.
    - **false**: The node compute is not synchronized.
    
    **Default Value**
    false
  --scale_out_switch
    optional    boolean    body    **Definition**
    
    Whether to enable the function for adding or deleting read replicas.
    
    **Constraints**
    
    - The function is only available when there is a proxy instance.
    
    - When using the function, do not use the private IP address for read to connect to your application.
    
    - Enabling the function switches the proxy instance's routing policy to load balancing.
    
    **Range**
    - **true**: The function for adding or deleting read replicas is enabled.
    - **false**: The function for adding or deleting read replicas is disabled.
    
    **Default Value**
    
    false
```

## Examples

1. Run `hcloud GaussDB UpdateServerlessComputeAbilityPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateServerlessComputeAbilityPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "max_readonly_node_count": 1,
    "max_vcpus": "value",
    "min_readonly_node_count": 1,
    "min_vcpus": "value",
    "need_update_nodes_compute_ability": true,
    "scale_out_switch": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateServerlessComputeAbilityPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
