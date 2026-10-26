# ListVulHostHosts

This API is used to query server vulnerabilities in the server view.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/host/hosts`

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
  --asset_value
    optional    string    query    **Definition**
    Asset importance.
    **Constraints**
    N/A
    **Range**
    - **important**: important asset
    - common: common asset
    - test: test asset
    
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
  --group_name
    optional    string    query    **Definition**
    Server group
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --handle_status
    optional    string    query    **Definition**
    Handling status of the server.
    **Constraints**
    N/A
    **Range**
    - unhandled: to be processed
    - **handled**
    
    **Default Value**
    N/A
  --host_id_list
    optional    string    query    **Definition**
    Server ID list. Use commas (,) to separate multiple server IDs.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 1850 characters.
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --node_type
    optional    string    query    **Definition**
    Node type.
    **Constraints**
    N/A
    **Range**
    - **cce**: CCE node
    - **not_cce**: non-CCE node
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --private_ip
    optional    string    query    **Definition**
    Private IP address of the server
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --public_ip
    optional    string    query    **Definition**
    EIP of the server
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --severity_level
    optional    string    query    **Definition**
    Server Risk Level
    **Constraints**
    N/A
    **Range**
    - **High**
    - **Medium**
    - **Low**
    - **Security**
    
    **Default Value**
    N/A
  --status
    optional    string    query    **Definition**
    Server contained in the vulnerability status.
    **Constraints**
    N/A
    **Range**
    - **vul_status_unfix**: not fixed
    - **vul_status_ignored**: ignored
    - **vul_status_verified**: verification in progress
    - **vul_status_fixing**: fixing
    - **vul_status_fixed**: fixed
    - **vul_status_reboot**: fixed and pending restart
    - **vul_status_failed**: fix failed
    - **vul_status_fix_after_reboot**: Restart the server and try again.
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListVulHostHosts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListVulHostHosts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_value": "value",
    "cluster_id": "value",
    "enterprise_project_id": "value",
    "group_name": "value",
    "handle_status": "value",
    "host_id_list": "value",
    "host_name": "value",
    "limit": 1,
    "node_type": "value",
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value",
    "severity_level": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListVulHostHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].host_id
    string    **Definition**
    Server ID
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].agent_id
    string    **Definition**
    Agent ID
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].region_name
    string    **Definition**
    Region.
    **Range**
    The value can contain 0 to 32 characters.
  data_list.[N].public_ip
    string    **Definition**
    Server EIP.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    0 to 4,096 characters
  data_list.[N].group_id
    string    **Definition**
    Server group ID.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].group_name
    string    **Definition**
    Server group name.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].os_type
    string    **Definition**
    OS type
    **Range**
      - **Linux**
      - **Windows**
  data_list.[N].asset_value
    string    **Definition**
    Asset importance.
    **Range**
    The value can contain 0 to 32 characters.
  data_list.[N].scan_time
    integer    **Definition**
    Last scanned
    **Range**
    Minimum value: 0; maximum value: 2^63-1
  data_list.[N].severity_level
    string    **Definition**
    Server risks
    **Range**
    The value can contain 0 to 32 characters.
  data_list.[N].score
    integer    **Definition**
    Server risk score
    **Range**
    The value range is 0 to 100.
  data_list.[N].version
    string    **Definition**
    Server quota.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].handle_status
    string    **Definition**
    Server quota.
    **Range**
    - unhandled: to be processed
    - **handled**
  data_list.[N].vul_num_with_repair_priority_list.[N].repair_priority
    string    **Definition**
    Vulnerability fixing priority.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].vul_num_with_repair_priority_list.[N].vul_num
    integer    **Definition**
    Number of vulnerabilities of this priority
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].vul_ids_info.linux_vul_id_list.[N]
    array<string>    **Definition**
    Linux vulnerability ID.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].vul_ids_info.windows_vul_id_list.[N]
    array<string>    **Definition**
    Windows vulnerability ID.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].vul_ids_info.webcms_vul_id_list.[N]
    array<string>    **Definition**
    Web-CMS vulnerability ID
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].vul_ids_info.app_vul_id_list.[N]
    array<string>    **Definition**
    Application vulnerability ID.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].vul_ids_info.urgent_vul_id_list.[N]
    array<string>    **Definition**
    Emergency vulnerability ID
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].node_type
    string    **Definition**
    Node type.
    **Constraints**
    N/A
    **Range**
    - **cce**: CCE node
    - **not_cce**: non-CCE node
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "5388b0d5f5c631e0584cbaad9d2e55ab77f1460fe9d9ffc90cfe578354411717",
      "asset_value": "common",
      "handle_status": "unhandled",
      "host_id": "17300e07-da2a-4d74-87c5-b6fad8a18704",
      "host_name": "ecs-00896674",
      "os_type": "Linux",
      "private_ip": "192.168.0.217",
      "public_ip": "100.93.7.22",
      "region_name": "cn-north-7",
      "scan_time": 176153356425,
      "score": 73,
      "severity_level": "Medium",
      "version": "hss.version.premium",
      "vul_ids_info": {
        "app_vul_id_list": [
          "HCVD-APP-CVE-2025-24813"
        ],
        "linux_vul_id_list": [
          "EulerOS-SA-2025-1049",
          "EulerOS-SA-2025-1053",
          "EulerOS-SA-2025-1054",
          "EulerOS-SA-2025-1057"
        ],
        "urgent_vul_id_list": [
          "URGENT-CVE-2021-44228"
        ],
        "webcms_vul_id_list": [
          "HCVD-WEBCMS-2025-111111"
        ],
        "windows_vul_id_list": [
          "KB5053594"
        ]
      },
      "vul_num_with_repair_priority_list": [
        {
          "repair_priority": "Critical",
          "vul_num": 0
        },
        {
          "repair_priority": "High",
          "vul_num": 4
        },
        {
          "repair_priority": "Medium",
          "vul_num": 12
        },
        {
          "repair_priority": "Low",
          "vul_num": 3
        }
      ]
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
