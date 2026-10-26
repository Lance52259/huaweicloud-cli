# ShowVulAffectedStatics

This API is used to query the numbers of affected servers and vulnerabilities.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/statistics/affected`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --category
    optional    string    query    **Definition**
    Type. The default value is **host**.
    **Constraints**
    N/A
    **Range**
    - **host**
    - **container**
    - **serverless**
    
    **Default Value**
    host
  --cluster_id
    optional    string    query    **Definition**
    Cluster ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --container_ids
    optional    array<string>    query    **Definition**
    Container ID set.
    **Constraints**
    N/A
    **Range**
    Minimum value: 1; Maximum value: 1,000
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
  --host_ids
    optional    array<string>    query    **Definition**
    Server ID set.
    **Constraints**
    N/A
    **Range**
    Minimum value: 1; Maximum value: 1,000
    **Default Value**
    N/A
  --is_container
    optional    boolean    query    **Definition**
    Whether it is the container scenario.
    **Constraints**
    N/A
    **Range**
    - **true**: container scenario
    - **false**: non-container scenario
    **Default Value**
    false
  --select_type
    optional    string    query    **Definition**
    Select vulnerabilities.
    **Constraints**
    N/A
    **Range**
    - all_vul: Select all vulnerabilities.
    - all_host: Select all server vulnerabilities.
    
    **Default Value**
    N/A
  --type
    optional    string    query    **Definition**
    Vulnerability type. This field is mandatory when select_type is set to all_vul.
    **Constraints**
    N/A
    **Range**
      - **linux_vul**: Linux vulnerabilities
      - **windows_vul**: Windows vulnerabilities
      - **web_cms**: Web-CMS vulnerabilities
    - **app_vul**: application vulnerabilities
      - **urgent_vul**: emergency vulnerabilities
    - **cluster_vul**: cluster vulnerability
    
    **Default Value**
    N/A
  --vul_ids
    optional    array<string>    query    **Definition**
    Vulnerability ID set.
    **Constraints**
    N/A
    **Range**
    Minimum value: 1; Maximum value: 1,000
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ShowVulAffectedStatics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowVulAffectedStatics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "cluster_id": "value",
    "container_ids": [
      "value1"
    ],
    "enterprise_project_id": "value",
    "host_ids": [
      "value1"
    ],
    "is_container": true,
    "select_type": "value",
    "type": "value",
    "vul_ids": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ShowVulAffectedStatics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  vul_num
    integer    **Definition**
    Number of affected vulnerabilities (calculated by vulnerability ID).
    **Range**
    The value range is 0 to 2,147,483,647.
  host_num
    integer    **Definition**
    Number of affected servers.
    **Range**
    The value range is 0 to 2,147,483,647.
  image_num
    integer    **Definition**
    Number of affected images.
    **Range**
    The value range is 0 to 2,147,483,647.
  container_num
    integer    **Definition**
    Number of affected containers
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].type
    string    **Definition**
    Vulnerability type.
    **Range**
      - **linux_vul**: Linux vulnerabilities
      - **windows_vul**: Windows vulnerabilities
      - **web_cms**: Web-CMS vulnerabilities
    - **app_vul**: application vulnerabilities
      - **urgent_vul**: emergency vulnerabilities
  data_list.[N].vul_num
    integer    **Definition**
    Number of vulnerabilities of this type
    **Range**
    The value range is 0 to 2,147,483,647.
  total_vul_num
    integer    **Definition**
    Total number of affected vulnerabilities (server + vulnerability)
    **Range**
    The value range is 0 to 2,147,483,647.
  extend_tips.[N]
    array<string>    **Definition**
    Vulnerability fixing tip.
    **Range**
    - **cce_kernel_vul_tips**: CCE kernel fixing tip
    - **ubuntu_pro_tips**: Ubuntu Pro fixing tip
  extend_text_tips.[N]
    array<string>    **Definition**
    Vulnerability fixing tip text
    **Range**
    0 to 4,096 characters
  disabled_operate_types.operate_type
    string    **Definition**
    Forbidden operation types
    **Range**
    - **immediate_repair**: fix
  disabled_operate_types.reason
    string    **Definition**
    Reason for disabling.
    **Range**
    0 to 4,096 characters
  cce_vul_num
    integer    **Definition**
    Number of CCE Vulnerabilities
    **Range**
    The value range is 0 to 2,147,483,647.
  basic_host_num
    integer    **Definition**
    Number of servers protected by the basic edition
    **Range**
    The value range is 0 to 2,147,483,647.
  cce_disabled_vul_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 0 to 64 characters.
  cce_disabled_vul_list.[N].host_id
    string    **Definition**
    Server ID
    **Range**
    The value can contain 0 to 64 characters.
  cce_disabled_vul_list.[N].vul_name
    string    **Definition**
    Vulnerability name.
    **Range**
    The value can contain 0 to 256 characters.
  cce_disabled_vul_list.[N].vul_id
    string    **Definition**
    Vulnerability Patch No.
    **Range**
    The value contains 0 to 256 characters.
  cce_disabled_vul_list.[N].operation_description
    string    **Definition**
    Shortcuts
    **Range**
    The value can contain 0 to 4,096 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "basic_host_num": 1,
  "cce_disabled_vul_list": [
    {
      "host_id": "cb193cfc-671a-4be6-bdcf-e0761d5ab734",
      "host_name": "ecs-yescrypt is deleted by mistake.",
      "operation_description": "This software is the core dependency software of the CCE cluster. If you upgrade this software, CCE functions may be abnormal. Do not upgrade this software by yourself. You can upgrade the cluster to the latest version and then reset the node. If the cluster version is the latest and the vulnerability persists after the node is reset, CCE will fix the vulnerability in later versions based on the Huawei Cloud vulnerability SLO. For details about the vulnerability fixing policy, see https://support.huaweicloud.com/bulletin-cce/cce_bulletin_0011.html.",
      "vul_id": "USN-7166-1",
      "vul_name": "USN-7166-1: Linux kernel vulnerabilities"
    },
    {
      "host_id": "cb193cfc-671a-4be6-bdcf-e0761d5ab734",
      "host_name": "ecs-yescrypt is deleted by mistake.",
      "operation_description": "This software is the core dependency software of the CCE cluster. If you upgrade this software, CCE functions may be abnormal. Do not upgrade this software by yourself. You can upgrade the cluster to the latest version and then reset the node. If the cluster version is the latest and the vulnerability persists after the node is reset, CCE will fix the vulnerability in later versions based on the Huawei Cloud vulnerability SLO. For details about the vulnerability fixing policy, see https://support.huaweicloud.com/bulletin-cce/cce_bulletin_0011.html.",
      "vul_id": "USN-7179-1",
      "vul_name": "USN-7179-1: Linux kernel vulnerabilities"
    }
  ],
  "cce_vul_num": 2,
  "container_num": 1,
  "data_list": [
    {
      "type": "linux_vul",
      "vul_num": 92
    },
    {
      "type": "windows_vul",
      "vul_num": 0
    },
    {
      "type": "web_cms",
      "vul_num": 0
    },
    {
      "type": "app_vul",
      "vul_num": 0
    },
    {
      "type": "urgent_vul",
      "vul_num": 0
    }
  ],
  "disabled_operate_types": {
    "operate_type": "immediate_repair",
    "reason": "xxx"
  },
  "extend_text_tips": [],
  "extend_tips": [],
  "host_num": 1,
  "image_num": 1,
  "total_vul_num": 92,
  "vul_num": 92
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
