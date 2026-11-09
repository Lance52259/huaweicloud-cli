# UpdateProtectionPolicy

This API is used to modify ransomware protection policies.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/ransomware/protection/policy`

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
  --operating_system
    required    string    body    **Definition**
    Operating systems that support the policy
    **Constraints**
    N/A
    **Range**
    There are two types:
      - Windows
      - Linux
    **Default Value**
    N/A
  --policy_id
    required    string    body    **Definition**
    ID of a protection policy to be modified. You can obtain the ID by calling the API for [Querying the Ransomware Protection Policy List](ListProtectionPolicy.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --policy_name
    required    string    body    **Definition**
    Policy Name
    **Constraints**
    N/A
    **Range**
    The value contains 0 to 128 characters.
    **Default Value**
    N/A
  --protection_directory
    required    string    body    **Definition**
    Protected directory.
    **Constraints**
    Separate multiple directories with semicolons (;). You can configure up to 20 directories.
    **Range**
    The value can contain 0 to 128 characters. Only the following special characters are allowed: ._+-. The value cannot start with a space. Up to 256 characters are allowed.
    **Default Value**
    N/A
  --protection_mode
    required    string    body    **Definition**
    Protective Actions
    **Constraints**
    N/A
    **Range**
    There are two types:
      - alarm_and_isolation: Report an alarm and isolate.
      - alarm_only: Only report alarms.
    **Default Value**
    N/A
  --protection_type
    required    string    body    **Definition**
    Types of files to be protected.
    **Constraints**
    N/A
    **Range**
    txt, csv, rtf, doc, docx, xls, xlsx, ppt, pptx, pdf, xml, json, sql, mdf, dbf, ldf, db, myd, wdb, si, cfs, cfe, fnm, fdx, fdt, tvx, tvf, tvd, tim, nvd, nvm, dvd, dvm, jpeg, bmp, gif, png, tiff, eps, mp3, mp4, avi, mpg, wmv, RMVB, mov, 3pg, swf, flv, rar, gz, tgz, zip, 7z, cpp, c, java, asp, php, python, html, js, vdi, vmdk, vdx, ovf, qcow2, vmem, vswp, img, bak, back, cer, crt, pem, key, csr
    **Default Value**
    N/A
  --agent_id_list.[N]
    optional    array<string>    body    **Definition**
    IDs of the agents for which the ransomware protection policy is enabled.
    **Constraints**
    N/A
    **Range**
    The maximum number of items in the list is 1,000.
    **Default Value**
    N/A
  --ai_protection_status
    optional    string    body    **Definition**
    Whether to enable AI ransomware protection.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
      - **opened**
      - **closed**
    **Default Value**
    N/A
  --bait_protection_status
    optional    string    body    **Definition**
    Whether to enable honeypot protection
    **Constraints**
    N/A
    **Range**
      - opened
    **Default Value**
    N/A
  --deploy_mode
    optional    string    body    **Definition**
    Whether to enable dynamic honeypots.
    **Constraints**
    N/A
    **Range**
    The options are as follows**:
      - **opened**
      - **closed**
    **Default Value**
    closed
  --exclude_directory
    optional    string    body    **Definition**
    (Optional) Excluded directory.
    **Constraints**
    Separate multiple directories with semicolons (;). You can configure up to 20 excluded directories.
    **Range**
    The value can contain 0 to 128 characters. Only the following special characters are allowed: ._+-. The value cannot start with a space. Up to 256 characters are allowed.
    **Default Value**
    N/A
  --process_whitelist.[N].hash
    optional    string    body    **Definition**
    Process hash.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --process_whitelist.[N].path
    optional    string    body    **Definition**
    Process path.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --runtime_detection_status
    optional    string    body    **Definition**
    Whether to perform runtime checks.
    **Constraints**
    N/A
    **Range**
    The options are as follows. Currently, it can only be disabled. This field is reserved.
      - **opened**
      - **closed**
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS UpdateProtectionPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS UpdateProtectionPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agent_id_list": [
      {}
    ],
    "ai_protection_status": "string",
    "bait_protection_status": "string",
    "deploy_mode": "string",
    "exclude_directory": "string",
    "operating_system": "string",
    "policy_id": "string",
    "policy_name": "string",
    "process_whitelist": [
      {
        "hash": "string",
        "path": "string"
      }
    ],
    "protection_directory": "string",
    "protection_mode": "string",
    "protection_type": "string",
    "runtime_detection_status": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS UpdateProtectionPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
