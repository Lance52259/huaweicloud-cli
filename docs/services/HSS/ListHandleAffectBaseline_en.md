# ListHandleAffectBaseline

This API is used to query the impact scope of a baseline check.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/baseline/check-rule/handle-affect-baseline`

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
  --action
    required    string    body    **Definition**
    Operation performed during the baseline check
    **Constraints**
    N/A
    **Range**
    - **add_to_whitelist
    - **ignore
    - **unignore
    - **fix  
    - **verify 
    **Default Value**
    N/A
  --handle_status
    required    string    body    **Definition**
    Status of the current check items
    **Constraints**
    N/A
    **Range**
    - **unhandled
    - **fix-failed
    - **fixing
    - **verifying
    - **ignored
    - **safe
    **Default Value**
    N/A
  --check_rule_list.[N].check_name
    optional    string    body    **Definition**
    Name of a baseline check
    **Constraints**
    N/A
    **Range**
    The value contains 0 to 256 characters.
    **Default Value**
    N/A
  --check_rule_list.[N].check_rule_id
    optional    string    body    **Definition**
    Check item ID.
    **Constraints**
    N/A
    **Range**
    The value contains 0 to 256 characters.
    **Default Value**
    N/A
  --check_rule_list.[N].standard
    optional    string    body    **Definition**
    Baseline check standard type
    **Constraints**
    N/A
    **Range**
    - **cn_standard**: DJCP MLPS compliance standard
    - **hw_standard**: Cloud security practice standard
    cis_standard**: general security standard
    **Default Value**
    N/A
  --host_id
    optional    string    body    **Definition**
    Host ID. If this field does not exist, the check item affects some hosts.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListHandleAffectBaseline --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListHandleAffectBaseline --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "add_to_whitelist",
    "check_rule_list": [
      {
        "check_name": "SSH",
        "check_rule_id": "1.1",
        "standard": "cn_standard"
      }
    ],
    "handle_status": "unhandled",
    "host_id": "40371a5d-11df-30fc-80fb-a7b61715cd92"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListHandleAffectBaseline --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_rule_num
    integer    **Definition**
    Total number of affected items
    **Range**
    0 to 5000
  rule_num
    integer    **Definition**
    Number of check items affected by the operation
    **Range**
    0 to 5000
  host_num
    integer    **Definition**
    Number of hosts affected by the operation
    **Range**
    0 to 5000
  data_list.[N].host_id
    string    **Definition**
    Host ID.
    **Range**
    The value contains 1 to 256 characters.
  data_list.[N].host_name
    string    **Definition**
    Server Name
    **Range**
    The value contains 1 to 64 characters.
  data_list.[N].public_ip
    string    **Definition**
    Server public IP address
    **Range**
    The value contains 0 to 128 characters.
  data_list.[N].private_ip
    string    **Definition**
    Server private IP address
    **Range**
    The value contains 0 to 2,048 characters.
  data_list.[N].asset_value
    string    **Definition**
    Asset importance. Its value can be**:
    **Range**
    - **important**: important asset
    - **common**: common asset
    - **test**: test asset
  data_list.[N].check_type
    string    **Definition**
    Name of the baseline check.
    **Range**
    The value contains 0 to 255 characters.
  data_list.[N].standard
    string    **Definition**
    Standard type. The options are as follows**:
    **Range**
    - **cn_standard**: DJCP MLPS compliance standard
    - **hw_standard**: Cloud security practice standard
    - **cis_standard**: general security standard
  data_list.[N].tag
    string    **Definition**
    Check type of check items in the baseline check.
    **Range**
    The value contains 0 to 128 characters.
  data_list.[N].check_rule_name
    string    **Definition**
    Name of check items in the baseline check.
    **Range**
    The value contains 0 to 2,048 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "asset_value": "common",
      "check_rule_name": "Rule: Restrict the access permission on **/etc/ssh/sshd_config**.",
      "check_type": "SSH",
      "host_id": "40371a5d-11df-30fc-80fb-a7b61715cd92",
      "host_name": "DESKTOP-Q3H4UP1",
      "private_ip": "192.168.10.5",
      "public_ip": "10.122.112.21",
      "standard": "hw_standard",
      "tag": "Access control"
    }
  ],
  "host_num": 2,
  "rule_num": 2,
  "total_rule_num": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
