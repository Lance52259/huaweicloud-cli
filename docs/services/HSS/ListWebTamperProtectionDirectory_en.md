# ListWebTamperProtectionDirectory

This API is used to query the list of protected container directories associated with the protection configuration.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/webtamper/protection-directories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --protection_config_id
    required    string    query    **Definition**
    Protection configuration ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --type
    required    string    query    **Definition**
    Web tamper protection type.
    **Constraints**
    N/A
    **Range**
    - **container_wtp**: container WTP
    **Default Value**
    N/A
  --container_id
    optional    string    query    **Definition**
    Affected container ID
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
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is 0.
  --protect_directory
    optional    string    query    **Definition**
    Protected directory.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --status
    optional    string    query    **Definition**
    Protection status
    **Constraints**
    This parameter is mandatory when **type** is set to **container_wtp**.
    **Range**
    - **protected**: protected
     - **protect_failed**: protection failed
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListWebTamperProtectionDirectory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListWebTamperProtectionDirectory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "container_id": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "protect_directory": "value",
    "protection_config_id": "value",
    "status": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListWebTamperProtectionDirectory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of protected container directories associated with the protection configuration.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].protect_directory
    string    **Definition**
    Cluster ID.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].status
    string    **Definition**
    Protection status
    **Range**
    - **protected**: protected
     - **protect_failed**: protection failed
  data_list.[N].failed_reason
    string    **Definition**
    Protection failure cause.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].backup_directory
    string    **Definition**
    Local backup path.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].exclude_child_directory_list.[N]
    array<string>    **Definition**
    Subdirectories to be excluded.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].exclude_file_list.[N]
    array<string>    **Definition**
    Subfiles to be excluded.
    **Range**
    The value can contain 1 to 256 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "backup_directory": "/var/temp/wtp_backup",
      "exclude_child_directory_list": [
        "/root/www/log"
      ],
      "exclude_file_list": [
        "/var/temp/wtp_backup"
      ],
      "failed_reason": "none",
      "protect_directory": "/root/www",
      "status": "protected"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
