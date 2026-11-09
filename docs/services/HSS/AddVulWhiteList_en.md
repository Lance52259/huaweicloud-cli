# AddVulWhiteList

This API is used to add a vulnerability whitelist item.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/vulnerability/white-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --rule_type
    required    string    body    **Definition**
    Whitelist rule type.
    **Constraints**
    N/A
    **Range**
    - **all_host**: The whitelist applies to all servers.
    - **specific_host**: The whitelist applies to a specified server.
    
    **Default Value**
    N/A
  --vul_ids.[N]
    required    array<string>    body    **Definition**
    Vulnerability ID.
    **Constraints**
    N/A
    **Range**
    The value contains 0 to 256 characters.
    **Default Value**
    N/A
  --vul_type
    required    string    body    **Definition**
    Vulnerability type.
    **Constraints**
    N/A
    **Range**
      - **linux_vul**: Linux vulnerabilities
      - **windows_vul**: Windows vulnerabilities
      - **web_cms**: Web-CMS vulnerabilities
    - **app_vul**: application vulnerabilities
    
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Description of a whitelist.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 1,000 characters
    **Default Value**
    N/A
  --host_ids.[N]
    optional    array<string>    body    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --with_ignore
    optional    boolean    body    **Definition**
    Ignore Scanned Vulnerabilities
    **Constraints**
    N/A
    **Range**
    **true**: Ignore.
    **false**: Do not ignore.
    **Default Value**
    true
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS AddVulWhiteList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS AddVulWhiteList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "some description",
    "host_ids": [
      {}
    ],
    "rule_type": "specific_host",
    "vul_ids": [
      {}
    ],
    "vul_type": "linux_vul",
    "with_ignore": true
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
hcloud HSS AddVulWhiteList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
