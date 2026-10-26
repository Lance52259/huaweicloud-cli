# ListHandleVuls

This API is used to query vulnerabilities handled today versus total handled vulnerabilities.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/handle/vulnerabilities`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --asset_value
    optional    string    query    **Definition**
    Asset importance.
    **Constraints**
    N/A
    **Range**
    - **important**: important asset
    - **common**: common asset
    - **test**: test asset
    **Default Value**
    N/A
  --cve_id
    optional    string    query    **Definition**
    CVE ID.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    
    **Default Value**
    N/A
  --group_name
    optional    string    query    **Definition**
    Server group name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    
    **Default Value**
    N/A
  --handle_circle
    optional    string    query    **Definition**
    Processing period.
    **Constraints**
    N/A
    **Range**
    - **today**: processed on the current day
    - **all**: processed on all days
    **Default Value**
    N/A
  --host_ip
    optional    string    query    **Definition**
    Server IP address.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 128 characters
    
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    
    **Default Value**
    N/A
  --label_list
    optional    string    query    **Definition**
    Vulnerability tag.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 128 characters
    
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
  --repair_priority
    optional    string    query    **Definition**
    Fixing priority.
    **Constraints**
    N/A
    **Range**
    
    - **Critical**: critical
    - **High**: high
    - **Medium**: medium
    - **Low**: low
    **Default Value**
    N/A
  --status
    optional    string    query    **Definition**
    Vulnerability status.
    **Constraints**
    N/A
    **Range**
    - **vul_status_ignored**: ignored
    - **vul_status_fixed**: fixed
    **Default Value**
    N/A
  --type
    optional    string    query    **Definition**
    Vulnerability type.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    
    **Default Value**
    N/A
  --vul_name
    optional    string    query    **Definition**
    Vulnerability name.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListHandleVuls --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListHandleVuls --skeleton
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
    "cve_id": "value",
    "group_name": "value",
    "handle_circle": "value",
    "host_ip": "value",
    "host_name": "value",
    "label_list": "value",
    "limit": 1,
    "offset": 1,
    "repair_priority": "value",
    "status": "value",
    "type": "value",
    "vul_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListHandleVuls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].label_list.[N]
    array<string>    **Definition**
    Vulnerability tag.
    **Range**
    The value can contain 0 to 65,534 characters.
  data_list.[N].repair_priority
    string    **Definition**
    Fixing priority.
    **Range**
    - **Critical**: critical
    - **High**: high
    - **Medium**: medium
    - **Low**: low
  data_list.[N].repair_success_num
    integer    **Definition**
    Number of successful fixes of the current vulnerability.
    **Range**
    Minimum value: 0; maximum value: 1000000
  data_list.[N].vul_id
    string    **Definition**
    Vulnerability ID.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].vul_name
    string    **Definition**
    Vulnerability name.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].cve_list.[N].cve_id
    string    **Definition**
    CVE ID
    **Range**
    The value can contain 1 to 32 characters.
  data_list.[N].cve_list.[N].cvss
    number    **Definition**
    CVSS score.
    **Range**
    Minimum value: 0; maximum value: 10
  data_list.[N].is_affected_business
    boolean    **Definition**
    Whether services are affected.
    **Range**
    - **true**: yes
    - **false**: no
  data_list.[N].host_id
    string    **Definition**
    Host ID.
    **Range**
    Length: 1 to 64 characters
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
  data_list.[N].host_name
    string    **Definition**
    Server name
    **Range**
    Length: 1 to 128 characters
  data_list.[N].asset_value
    string    **Definition**
    Server asset importance.
    **Range**
    - **important**
    - **common**
    - **test**
  data_list.[N].status
    string    **Definition**
    Vulnerability status.
    **Range**
    Length: 0 to 32 characters
  data_list.[N].first_scan_time
    integer    **Definition**
    First scan time.
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
  data_list.[N].scan_time
    integer    **Definition**
    Last scan time.
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
  data_list.[N].disabled_operate_types.[N].operate_type
    string    **Definition**
    Operation type.
    **Range**
    
    - **ignore**: ignore
    - **not_ignore**: unignore
    - **immediate_repair**: fix
    - **manual_repair**: manual fix
    - **verify**: verify
    - **add_to_whitelist**: add to whitelist
  data_list.[N].disabled_operate_types.[N].reason
    string    **Definition**
    Reason why an operation cannot be performed.
    **Range**
    The value can contain 0 to 512 characters.
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Minimum value: 0; maximum value: 100000000
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "asset_value": "important",
      "cve_list": [
        {
          "cve_id": "CVE-2020-36777",
          "cvss": 5.5
        },
        {
          "cve_id": "CVE-2024-44987",
          "cvss": 7.8
        }
      ],
      "disabled_operate_types": [
        {
          "operate_type": "ignore",
          "reason": "xxx"
        }
      ],
      "first_scan_time": 1733363485076,
      "host_id": "17300e07-da2a-4d74-87c5-b6fad8a18704",
      "host_name": "ecs-00896674",
      "is_affected_business": false,
      "label_list": [
        "Restart required.",
        "Vulnerabilities are easy to exploit.",
        "Remote network attack",
        "Competition condition"
      ],
      "private_ip": "192.168.0.217",
      "public_ip": "100.93.7.22",
      "repair_priority": "High",
      "repair_success_num": 0,
      "scan_time": 1734439020824,
      "status": "vul_status_fixed",
      "vul_id": "EulerOS-SA-2024-2832",
      "vul_name": "EulerOS-SA-2024-2832 kernel security update"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
