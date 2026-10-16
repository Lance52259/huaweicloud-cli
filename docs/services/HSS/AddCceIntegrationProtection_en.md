# AddCceIntegrationProtection

This API is used to create a CCE integrated protection configuration.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/container/kubernetes/clusters/protection-enable`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --cce_protection_type
    required    string    body    **Definition**
    CCE protection type.
    **Constraints**
    Currently, only cluster-level protection is supported.
    **Range**
    The options are as follows:
    - **cluster_level**: cluster-level protection
    - **node_level**: node-level protection
    **Default Value**
    N/A
  --charging_mode
    required    string    body    **Definition**
    Billing mode.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
    - **on_demand**: pay-per-use
    - **free_security_check**: free of charge
    **Default Value**
    N/A
  --cluster_name
    required    string    body    Cluster name
  --cluster_type
    required    string    body    **Definition**
    CCE cluster type.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
    - **existing**: existing cluster
    - **adding**: new cluster
    **Default Value**
    N/A
  --cluster_id
    optional    string    body    **Definition**
    Cluster ID.
    **Constraints**
    A new cluster does not have a cluster ID. For an existing cluster, its ID is mandatory.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --prefer_packet_cycle
    optional    boolean    body    Yearly/Monthly quotas are preferentially used. The default value is **false**.
```

## Examples

1. Run `hcloud HSS AddCceIntegrationProtection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS AddCceIntegrationProtection --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cce_protection_type": "value",
    "charging_mode": "value",
    "cluster_id": "value",
    "cluster_name": "value",
    "cluster_type": "value",
    "prefer_packet_cycle": true
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS AddCceIntegrationProtection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
