# ListWebTamperProtectionContainer

This API is used to query the list of containers associated with the protection configuration.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/webtamper/protection-containers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --protection_config_id
    required    string    query    **Definition**
    Protection configuration ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --container_id
    optional    string    query    **Definition**
    Affected container ID
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --container_name
    optional    string    query    **Definition**
    Container name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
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
  --host_id
    optional    string    query    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server Name
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --host_private_ip
    optional    string    query    **Definition**
    Server private IP address
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is 0.
  --status
    optional    string    query    **Definition**
    Protection status
    **Constraints**
    N/A
    **Range**
    - **protected**: protected
    - **partial_protected**: partially protected
     - **protect_failed**: protection failed
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListWebTamperProtectionContainer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListWebTamperProtectionContainer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "container_id": "value",
    "container_name": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_name": "value",
    "host_private_ip": "value",
    "limit": 1,
    "offset": 1,
    "protection_config_id": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListWebTamperProtectionContainer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of containers associated with the protection configuration.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].status
    string    description: |
    **Definition**
    Protection status.
    **Range**
      - **protected**: protected
      - **partial_protected**: partially protected
      - **protect_failed**: protection failed
  data_list.[N].container_id
    string    **Definition**
    Container ID
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].container_name
    string    **Definition**
    Container name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].image_name
    string    **Definition**
    Image
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].image_version
    string    **Definition**
    Image version
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].pod_name
    string    **Definition**
    Pod name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].pod_ip
    string    **Definition**
    Pod IP address.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].namespace
    string    **Definition**
    Namespace.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].all_directory_nums
    integer    **Definition**
    Total number of protected directories.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].protected_directory_nums
    integer    **Definition**
    Number of successful protection records.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].host_info.host_id
    string    **Definition**
    Host ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].host_info.host_name
    string    **Definition**
    Host Name
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].host_info.public_ip
    string    **Definition**
    Server EIP.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].host_info.private_ip
    string    **Definition**
    Private IP address of the server.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].host_info.asset_value
    string    **Definition**
    Server asset importance.
    **Range**
    - **important**
    - **common**
    - **test**
  data_list.[N].host_info.os_type
    string    **Definition**
    OS Type
    **Range**
    The options are as follows:
      - **Linux**
      - **Windows**
  data_list.[N].host_info.os_name
    string    **Definition**
    System Name
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].host_info.host_status
    string    **Definition**
    Server Status
    **Range**
    The options are as follows:
    - **ACTIVE**: running
    - **SHUTOFF**: shut down
    - **BUILDING**: creating
    - **ERROR**: faulty
  data_list.[N].host_info.agent_status
    string    **Definition**
    Agent Status
    **Range**
    The options are as follows:
    - **installed**
    - **not_installed**
    - **online**
    - **offline**
    - **install_failed**
    - **installing**
  data_list.[N].cluster_info.cluster_id
    string    **Definition**
    Cluster ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].cluster_info.cluster_name
    string    **Definition**
    Cluster name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].cluster_info.cluster_type
    string    **Definition**
    Cluster type.
    **Range**
    The value can contain 1 to 128 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "all_directory_nums": 1,
      "cluster_info": {
        "cluster_id": "1111",
        "cluster_name": "test_cluster",
        "cluster_type": "cce"
      },
      "container_id": "test_contain",
      "container_name": "aa",
      "host_info": {
        "agent_status": "installing",
        "asset_value": "important",
        "host_id": "111",
        "host_name": "test_host",
        "host_status": "ACTIVE",
        "os_name": "",
        "os_type": "Linux",
        "private_ip": "111",
        "public_ip": "111"
      },
      "image_name": "aa",
      "image_version": "1.0",
      "namespace": "name",
      "pod_ip": "11",
      "pod_name": "11",
      "protected_directory_nums": 1,
      "status": "protected"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
