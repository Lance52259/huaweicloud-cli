# AddCceIntegrationProtection

This API is used to create a CCE integrated protection configuration.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/container/kubernetes/clusters/protection-enable`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS AddCceIntegrationProtection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS AddCceIntegrationProtection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cce_protection_type": "default",
    "charging_mode": "default",
    "cluster_id": "default",
    "cluster_name": "default",
    "cluster_type": "default",
    "prefer_packet_cycle": false
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS AddCceIntegrationProtection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
