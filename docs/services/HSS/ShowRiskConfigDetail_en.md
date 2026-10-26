# ShowRiskConfigDetail

This API is used to query the check result of a specified security configuration item.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/baseline/risk-config/{{check_name}}/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --check_name
    required    string    path    **Definition**
    Configuration check baseline name, for example, SSH, CentOS 7, or Windows.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --standard
    required    string    query    **Definition**
    Standard type.
    **Constraints**
    N/A
    **Range**
    - **cn_standard**: DJCP MLPS compliance standard
    - **hw_standard**: Cloud security practice standard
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
    Server ID. If this parameter is not specified, all the servers of the user are queried.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ShowRiskConfigDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowRiskConfigDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "check_name": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "host_id": "value",
    "limit": 1,
    "offset": 1,
    "standard": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ShowRiskConfigDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  severity
    string    **Definition**
    Risk level.
    **Range**
    - **Low**
    - **Medium**
    - **High**
  check_type
    string    **Definition**
    Configuration check (baseline) type, for example, SSH, CentOS 7, Windows Server 2019 R2, Windows Server 2016 R2, and MySQL5-Windows.
    **Range**
    N/A
  check_type_desc
    string    **Definition**
    Description of the configuration check (baseline) type, including the standards for the check items contained in the current baseline and the items that can be audited.
    **Range**
    N/A
  check_rule_num
    integer    **Definition**
    Total number of check items of the current configuration check (baseline) type. For example, if the standard type of the SSH baseline is **hw_standard**, HSS provides 17 check items, but only five check items of the SSH baseline are checked on all servers. Therefore, the value of **check_rule_num** is 5. If all the check items are checked on a server, the value of **check_rule_num** is 17.
    **Range**
    N/A
  failed_rule_num
    integer    **Definition**
    Number of failed check items. If a server fails to pass a check item in **check_rule_num**, the item is counted in **failed_rule_num**.
    **Range**
    N/A
  passed_rule_num
    integer    **Definition**
    Number of passed check items. If a server passes a check item in **check_rule_num**, the check item is counted in **passed_rule_num**.
    **Range**
    N/A
  ignored_rule_num
    integer    **Definition**
    Number of ignored check items. If a server ignores a check item in **check_rule_num**, the check item is counted in **ignored_rule_num**.
    **Range**
    N/A
  host_num
    integer    **Definition**
    Number of affected servers, that is, the number of servers where the current baseline check is performed.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "check_rule_num": 17,
  "check_type": "SSH",
  "check_type_desc": "This policy checks the basic security configuration items of the SSH service to improve the security of the SSH service.",
  "failed_rule_num": 15,
  "host_num": 2,
  "ignored_rule_num": 1,
  "passed_rule_num": 14,
  "severity": "Medium"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
