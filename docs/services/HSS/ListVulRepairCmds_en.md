# ListVulRepairCmds

This API is used to query the vulnerability fixing command list.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/vulnerability/repair-cmds`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --category
    optional    string    query    **Definition**
    Type
    **Constraints**
    N/A
    **Range**
    - **host**
    - **container**
    - **serverless**
    
    **Default Value**
    host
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
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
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
    The default value is **0**.
  --vul_name
    optional    string    query    **Definition**
    Vulnerability name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --cluster_id
    optional    string    body    **Definition**
    Cluster ID.
    **Constraints**
    N/A
    **Range**
    The value contains 0 to 256 characters.
    **Default Value**
    N/A
  --data_list.[N].host_id_list.[N]
    optional    array<string>    body    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    
    **Default Value**
    N/A
  --data_list.[N].vul_id
    optional    string    body    **Definition**
    Vulnerability ID.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    
    **Default Value**
    N/A
  --host_data_list.[N].host_id
    optional    string    body    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    
    **Default Value**
    N/A
  --host_data_list.[N].vul_id_list.[N]
    optional    array<string>    body    **Definition**
    Vulnerability ID.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    
    **Default Value**
    N/A
  --is_container
    optional    boolean    body    **Definition**
    Whether it is the container scenario.
    **Constraints**
    N/A
    **Range**
    - **true**: container scenario
    - **false**: non-container scenario
    **Default Value**
    false
  --select_type
    optional    string    body    **Definition**
    All vulnerabilities are selected. The priority of this parameter is higher than that of **data_list** and **host_data_list**.
    **Constraints**
    N/A
    **Range**
    - all_vul: Select all vulnerabilities.
    - all_host: Select all server vulnerabilities.
    - all_vul_container_host: Select all container nodes.
    - all_vul_container: Select all containers.
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListVulRepairCmds --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListVulRepairCmds --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster_id": "ebxxxx33-1xx5-1xx0-axx6-0255xxxxxx09",
    "data_list": [
      {
        "host_id_list": [
          {}
        ],
        "vul_id": "SUSE-SU-2022:2689-1"
      }
    ],
    "host_data_list": [
      {
        "host_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
        "vul_id_list": [
          {}
        ]
      }
    ],
    "is_container": false,
    "select_type": "all_vul"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "vul_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListVulRepairCmds --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Minimum value: 0; maximum value: 10000
  data_list.[N].host_id
    string    **Definition**
    Server ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].host_name
    string    **Definition**
    Server name
    **Range**
    Length: 1 to 256 characters
  data_list.[N].public_ip
    string    **Definition**
    Server EIP.
    **Range**
    Length: 0 to 128 characters
  data_list.[N].private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    Length: 0 to 128 characters
  data_list.[N].asset_value
    string    **Definition**
    Server asset importance.
    **Range**
    - **important**: important asset
    - **common**: common asset
    - **test**: test asset
  data_list.[N].vul_name
    string    **Definition**
    Vulnerability name.
    **Range**
    Length: 0 to 256 characters
  data_list.[N].vul_id
    string    **Definition**
    Vulnerability ID.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].repair_cmd
    string    **Definition**
    Fix command.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].image_name
    string    **Definition**
    Associated image name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].image_id
    string    **Definition**
    Associated image ID.
    **Range**
    The value can contain 1 to 256 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "asset_value": "common",
      "host_id": "bcxxxxad-6xxb-4xx4-8xxc-9127xxxxxxd7",
      "host_name": "ecs-test-01",
      "image_id": "image_id",
      "image_name": "image_name",
      "private_ip": "192.168.0.1",
      "public_ip": "100.1.1.0",
      "repair_cmd": "yum update freetype",
      "vul_id": "UTSA-2023-001306",
      "vul_name": "[Security notice: UTSA-2023-001306] - [CVE-2023-2004]"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
