# ListCommonHost

This API is used to query the server list. (Public API)

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/common/hosts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    N/A
  --agent_status
    optional    string    query    **Definition**
    Agent status.
    **Constraints**
    N/A
    **Range**
    - **installed**
    - **not_installed**
     - **online**
    - **offline**
    - **install_failed**
    - **installing**
    
    **Default Value**
    N/A
  --asset_value
    optional    string    query    **Definition**
    Asset importance.
    **Constraints**
    N/A
    **Range**
    - **important**
    - **common**
    - **test**
    
    **Default Value**
    N/A
  --cluster_id
    optional    string    query    **Definition**
    Cluster ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --cluster_name
    optional    string    query    **Definition**
    Cluster name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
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
  --feature_name
    optional    string    query    **Definition**
    Policy name.
    **Constraints**
    N/A
    **Range**
    **Range**
    - **av_detect_feature**: anti-virus policy
    
    **Default Value**
    None
  --group_id
    optional    string    query    **Definition**
    Unique ID of a server group.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --host_id
    optional    string    query    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server name
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --private_ip
    optional    string    query    **Definition**
    Server private IP address.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --public_ip
    optional    string    query    **Definition**
    Server EIP.
    **Constraints**
    N/A
    **Range**
    For IPv4, the value contains 7 to 15 characters. For IPv6, the value contains 15 to 39 characters.
    **Default Value**
    None
  --version_name_lower
    optional    string    query    **Definition**
    The edition enabled on the server is lower than this value.
    **Constraints**
    N/A
    **Range**
    - **hss.version.basic**: basic edition
    - **hss.version.advanced**: professional edition
    - **hss.version.enterprise**: enterprise edition
    - **hss.version.premium**: premium edition
    - **hss.version.wtp**: WTP edition
    - **hss.version.container.enterprise**: container edition
    
    **Default Value**
    N/A
  --version_name_upper
    optional    string    query    **Definition**
    The edition enabled on the server is higher than this value.
    **Constraints**
    N/A
    **Range**
    - **hss.version.basic**: basic edition
    - **hss.version.advanced**: professional edition
    - **hss.version.enterprise**: enterprise edition
    - **hss.version.premium**: premium edition
    - **hss.version.wtp**: WTP edition
    - **hss.version.container.enterprise**: container edition
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListCommonHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListCommonHost --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_status": "value",
    "asset_value": "value",
    "cluster_id": "value",
    "cluster_name": "value",
    "enterprise_project_id": "value",
    "feature_name": "value",
    "group_id": "value",
    "host_id": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value",
    "version_name_lower": "value",
    "version_name_upper": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListCommonHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].host_id
    string    **Definition**
    Unique ID of a server.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].host_name
    string    **Definition**
    Server name
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].public_ip
    string    **Definition**
    Server EIP.
    **Range**
    For IPv4, the value contains 7 to 15 characters. For IPv6, the value contains 15 to 39 characters.
  data_list.[N].private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].agent_id
    string    **Definition**
    Unique ID of the antivirus agent installed on a server, which is used to associate the server with the antivirus service.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].os_type
    string    **Definition**
    OS type.
    **Range**
    - **Linux**
    - **Windows**
  data_list.[N].host_status
    string    **Definition**
    Server status
    **Range**
    - **ACTIVE**: The instance is running.
    - **SHUTOFF**: shut down
    - **BUILDING**: creating
    - **ERROR**: faulty
  data_list.[N].agent_status
    string    **Definition**
    Agent status.
    **Range**
    - **installed**
    - **not_installed**
     - **online**
    - **offline**
    - **install_failed**
    - **installing**
  data_list.[N].os_name
    string    **Definition**
    OS name.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].os_version
    string    **Definition**
    OS version.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].asset_value
    string    **Definition**
    Asset importance.
    **Constraints**
    N/A
    **Range**
    - **important**
    - **common**
    - **test**
    
    **Default Value**
    N/A
  data_list.[N].cluster_id
    string    **Definition**
    Cluster ID.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].cluster_name
    string    **Definition**
    Cluster name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].group_id
    string    **Definition**
    Server group ID.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].group_name
    string    **Definition**
    Cluster name.
    **Range**
    The value can contain 1 to 256 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "b3a68e22d489e46d7b4d3fc0706b8e196cfb337cf2a440e1baa6d49c5e321de3",
      "host_id": "c99059b9-a0c1-4314-ad0b-b0b23e173ca2",
      "host_name": "host-10-0-0-116",
      "os_type": "Linux",
      "private_ip": "10.0.0.116,172.17.0.1",
      "public_ip": "100.84.113.111"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
