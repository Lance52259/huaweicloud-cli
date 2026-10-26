# ListProtectionPolicy

This API is used to query the protection policy list of ransomware.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/ransomware/protection/policy`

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
    Start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    0
  --operating_system
    optional    string    query    **Definition**
    OS supported by the policy.
    **Constraints**
    N/A
    **Range**
    Its value can be:
      - **Windows**
      - **Linux**
    **Default Value**
    N/A
  --policy_name
    optional    string    query    **Definition**
    Protection policy name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 255 characters.
    **Default Value**
    N/A
  --protect_policy_id
    optional    string    query    **Definition**
    Protection policy ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListProtectionPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListProtectionPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "operating_system": "value",
    "policy_name": "value",
    "protect_policy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListProtectionPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of policies.
    **Range**
    Value range: 0 to 2,097,152
  data_list.[N].policy_id
    string    **Definition**
    Policy ID
    **Range**
    The value contains 0 to 128 characters.
  data_list.[N].policy_name
    string    **Definition**
    Protection policy name
    **Range**
    The value contains 1 to 128 characters.
  data_list.[N].protection_mode
    string    **Definition**
    Action.
    **Range**
    The options are as follows:
      - **alarm_and_isolation**: Report an alarm and isolate
      - **alarm_only**: Only report an alarm
  data_list.[N].bait_protection_status
    string    **Definition**
    Whether to enable honeypot protection.
    **Range**
    The options are as follows. By default, honeypot protection is enabled.
      - **opened**
  data_list.[N].deploy_mode
    string    **Definition**
    Whether to enable dynamic honeypot protection.
    **Range**
    The options are as follows. By default, dynamic honeypot protection is disabled.
      - **opened**
      - **closed**
  data_list.[N].protection_directory
    string    **Definition**
    Protected directory
    **Range**
    The value contains 1 to 128 characters.
  data_list.[N].protection_type
    string    **Definition**
    Types of files to be protected.
    **Range**
    txt, csv, rtf, doc, docx, xls, xlsx, ppt, pptx, pdf, xml, json, sql, mdf, dbf, ldf, db, myd, wdb, si, cfs, cfe, fnm, fdx, fdt, tvx, tvf, tvd, tim, nvd, nvm, dvd, dvm, jpeg, bmp, gif, png, tiff, eps, mp3, mp4, avi, mpg, wmv, RMVB, mov, 3pg, swf, flv, rar, gz, tgz, zip, 7z, cpp, c, java, asp, php, python, html, js, vdi, vmdk, vdx, ovf, qcow2, vmem, vswp, img, bak, back, cer, crt, pem, key, csr
  data_list.[N].exclude_directory
    string    **Definition**
    (Optional) excluded directory
    **Range**
    The value contains 1 to 128 characters.
  data_list.[N].runtime_detection_status
    string    **Definition**
    Whether to perform runtime checks.
    **Range**
    The options are as follows. Currently, it can only be disabled. This field is reserved.
      - **opened**
      - **closed**
  data_list.[N].runtime_detection_directory
    string    **Definition**
    Runtime check directory. This field is reserved.
    **Range**
    The value contains 1 to 128 characters.
  data_list.[N].count_associated_server
    integer    **Definition**
    Number of associated servers
    **Range**
    Value range: 0-2097152
  data_list.[N].operating_system
    string    **Definition**
    OS type.
    - Linux
    - Windows
    **Range**
    The value contains 1 to 128 characters.
  data_list.[N].process_whitelist.[N].path
    string    **Definition**
    Process path.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  data_list.[N].process_whitelist.[N].hash
    string    **Definition**
    Process hash.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  data_list.[N].default_policy
    integer    **Definition**
    Whether a policy is the default policy.
    **Range**
    The options are as follows:
      - **0**: non-default policy
      - **1**: default policy
  data_list.[N].ai_protection_status
    string    **Definition**
    Whether to enable AI ransomware protection.
    **Range**
      - **opened**
      - **closed**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "bait_protection_status": "opened",
      "count_associated_server": 0,
      "exclude_directory": "/opt",
      "operating_system": "Linux",
      "policy_id": "4117d16-074b-41ae-b7d7-9cc25ee258",
      "policy_name": "test",
      "protection_directory": "/dd",
      "protection_mode": "alarm_only",
      "protection_type": "docx",
      "runtime_detection_status": "closed"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
