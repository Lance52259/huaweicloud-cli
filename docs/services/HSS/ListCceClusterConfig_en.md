# ListCceClusterConfig

This API is used to query cluster configuration.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/container/kubernetes/clusters/configs/batch-query`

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
  --cluster_info_list.[N].cluster_id
    required    string    body    Cluster ID
  --cluster_info_list.[N].cluster_name
    required    string    body    Cluster name
  --cluster_id_list.[N]
    optional    array<string>    body    Cluster ID list
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListCceClusterConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListCceClusterConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster_id_list": [
      {}
    ],
    "cluster_info_list": [
      {
        "cluster_id": "cluster id",
        "cluster_name": "my_cluster_name"
      }
    ]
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
hcloud HSS ListCceClusterConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of configurations
  data_list.[N].cluster_id
    string    Cluster ID
  data_list.[N].protect_node_num
    integer    Number of protected nodes in a cluster
  data_list.[N].protect_interrupt_node_num
    integer    Number of nodes with protection interruption in a cluster
  data_list.[N].protect_degradation_node_num
    integer    Number of nodes where the cluster protection is downgraded.
  data_list.[N].unprotect_node_num
    integer    Number of nodes with protection interruption in a cluster
  data_list.[N].node_total_num
    integer    Total number of nodes in a cluster
  data_list.[N].cluster_name
    string    Cluster name
  data_list.[N].charging_mode
    string    **Definition**
    Billing mode.
    **Range**
    The options are as follows**:
    - **on_demand**: pay-per-use
    - **free**: free of charge
  data_list.[N].prefer_packet_cycle
    integer    Yearly/Monthly quotas are preferentially used. The default value is **0**.
  data_list.[N].protect_type
    string    **Definition**
    CCE cluster protection type
    **Range**
    - **cluster_level**: cluster level
    - **node_level**: node level
  data_list.[N].protect_status
    string    **Definition**
    Protection status.
    **Range**
    - **protecting**: Resources are protected.
    - **part_protect**: Resources are partially protected.
    - **creating**: Protection is being enabled.
    - **error_protect**: The protection is abnormal.
    - **unprotect**: Resources are not protected.
    - **wait_protect**: Resources are to be protected.
  data_list.[N].cluster_type
    string    **Definition**
    Cluster type.
    **Range**
    - **existing**: existing cluster
    - **adding**: new cluster
  data_list.[N].fail_reason
    string    fail reason
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cluster_id": "6a321faa6e6c4a18b5bf19dd9543test",
      "protect_status": "unprotect"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
