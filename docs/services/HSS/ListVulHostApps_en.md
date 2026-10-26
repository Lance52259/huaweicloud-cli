# ListVulHostApps

This API is used to query details about the software list of affected servers.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/{{host_id}}/apps`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    
    **Default Value**
    N/A
  --container_id
    optional    string    query    **Definition**
    ID of the container where the vulnerability exists.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 128 characters
    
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
  --handle_status
    optional    string    query    **Definition**
    Vulnerability handling status.
    **Constraints**
    N/A
    **Range**
    - **handled**
    - **unhandled**
    **Default Value**
    N/A
  --is_container
    optional    boolean    query    **Definition**
    Whether the container scenario is involved.
    **Constraints**
    N/A
    **Range**
    - **true**: container scenario
    - **false**: non-container scenario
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
  --vul_id
    optional    string    query    **Definition**
    Vulnerability ID.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListVulHostApps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListVulHostApps --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "container_id": "value",
    "enterprise_project_id": "value",
    "handle_status": "value",
    "is_container": true,
    "limit": 1,
    "offset": 1,
    "vul_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListVulHostApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].app_name
    string    **Definition**
    App name
    **Range**
    Length: 1 to 128 characters
  data_list.[N].path
    string    **Definition**
    Path of the software that has vulnerabilities. This field is available only when you query vulnerabilities that have software paths, such as application vulnerabilities and emergency vulnerabilities. (Note: This field is about to be discarded. Use the **paths** field to obtain software path information.)
    **Range**
    Length: 1 to 512 characters
  data_list.[N].paths.[N].app_path
    string    **Definition**
    Path of the software that has vulnerabilities.
    **Range**
    Length: 1 to 512 characters
  data_list.[N].paths.[N].app_version
    string    **Definition**
    Software version
    **Range**
    Length: 1 to 64 characters
  data_list.[N].paths.[N].status
    string    **Definition**
    Vulnerability status.
    **Range**
    - **vul_status_unfix**: not handled
    - **vul_status_ignored**: ignored
    - **vul_status_verified**: verification in progress
    - **vul_status_fixing**: fixing
    - **vul_status_fixed**: fixed
    - **vul_status_reboot**: fixed and pending restart
    - **vul_status_failed**: fix failed
    - **vul_status_fix_after_reboot**: Restart the server and try again.
  data_list.[N].rule
    string    **Definition**
    Vulnerability matching rule hit by software.
    **Range**
    Length: 1 to 512 characters
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "app_name": "mysql",
      "path": "/usr/sbin",
      "paths": [
        {
          "app_path": "/usr/sbin",
          "app_version": "5.7.22",
          "status": "vul_status_unfix"
        }
      ],
      "rule": "Your mysql version has this vulnerability. Current version: 5.7.22 Versions with this vulnerability: (5.7.0,5.7.24)"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
