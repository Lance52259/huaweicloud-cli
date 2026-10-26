# ListRiskConfigs

This API is used to query the result list of a user's server security configuration check.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/baseline/risk-configs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --check_name
    optional    string    query    **Definition**
    Configuration check baseline name, for example, SSH, CentOS 7, or Windows.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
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
  --group_id
    optional    string    query    **Definition**
    Policy group ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --host_id
    optional    string    query    **Definition**
    Server ID.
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
  --severity
    optional    string    query    **Definition**
    Risk level.
    **Constraints**
    N/A
    **Range**
    - **Security**
    - **Low**
    - **Medium**
    - **High**
    **Default Value**
    N/A
  --standard
    optional    string    query    **Definition**
    Standard type.
    **Constraints**
    N/A
    **Range**
    - **cn_standard**: DJCP MLPS compliance standard
    - **hw_standard**: Cloud security practice standard
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListRiskConfigs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListRiskConfigs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "check_name": "value",
    "enterprise_project_id": "value",
    "group_id": "value",
    "host_id": "value",
    "limit": 1,
    "offset": 1,
    "severity": "value",
    "standard": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListRiskConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of records.
    **Range**
    N/A
  data_list.[N].severity
    string    **Definition**
    Risk level.
    **Range**
    - **Low**
    - **Medium**
    - **High**
  data_list.[N].check_name
    string    **Definition**
    Configuration check baseline name, for example, SSH, CentOS 7, or Windows.
    **Range**
    N/A
  data_list.[N].baseline_name
    string    **Definition**
    Name of a baseline, for example, SSH application baseline check, CentOS 7 system baseline check, and Windows system baseline check.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].key
    string    **Definition**
    Unique value of the configuration check (baseline), for example, SSH, CentOS 7, or Windows.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].check_type
    string    **Definition**
    Baseline type. The values for **check_type** and **check_name** are the same for Linux servers. For example, they can both be set to **SSH** or **CentOS 7**. For Windows servers, the values for **check_type** and **check_name** are different. For example, **check_type** can be set to **Windows Server 2019 R2** or **Windows Server 2016 R2**.
    **Range**
    N/A
  data_list.[N].standard
    string    **Definition**
    Standard type.
    **Range**
    - **cn_standard**: DJCP MLPS compliance standard
    - **hw_standard**: Cloud security practice standard
  data_list.[N].executable_file_path
    string    **Definition**
    Path information of the configuration check (baseline).
    **Range**
    N/A
  data_list.[N].check_rule_num
    integer    **Definition**
    Total number of check items of the current configuration check (baseline) type. For example, if the standard type of the SSH baseline is **hw_standard**, HSS provides 17 check items, but only five check items of the SSH baseline are checked on all servers. Therefore, the value of **check_rule_num** is 5. If all the check items are checked on a server, the value of **check_rule_num** is 17.
    **Range**
    N/A
  data_list.[N].failed_rule_num
    integer    **Definition**
    Number of failed check items. If a server fails to pass a check item in **check_rule_num**, the item is counted in **failed_rule_num**.
    **Range**
    N/A
  data_list.[N].host_num
    integer    **Definition**
    Number of affected servers, that is, the number of servers where the current baseline check is performed.
    **Range**
    N/A
  data_list.[N].scan_time
    integer    **Definition**
    Latest check time (ms).
    **Range**
    N/A
  data_list.[N].check_type_desc
    string    **Definition**
    Description of the configuration check (baseline) type, including the standards for the check items contained in the current baseline and the items that can be audited.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "check_name": "Docker",
      "check_rule_num": 25,
      "check_type": "Docker",
      "check_type_desc": "Configuring security audit of Docker's host configurations and container-running-related contents based on Docker Container Security Specifications V1_0.",
      "failed_rule_num": 20,
      "host_num": 0,
      "scan_time": 1661716860935,
      "severity": "High",
      "standard": "hw_standard"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
