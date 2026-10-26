# ListVulWhiteListVulOptions

This API is used to query the vulnerability options added to the whitelist.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/white-list/vulnerability-options`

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
  --category
    optional    string    query    **Definition**
    Category (If this parameter is not transferred, server vulnerabilities are queried by default.)
    **Constraints**
    N/A
    **Range**
      - host: host vulnerability
    - image: image vulnerability
    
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
  --image_type
    optional    string    query    **Definition**
    Image type. This parameter is mandatory when category is set to image.
    **Constraints**
    N/A
    **Range**
    - **local_image**: local image
    - **registry**: repository image
    
    **Default Value**
    N/A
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
    The value contains 0 to 256 characters.
    **Default Value**
    N/A
  --vul_type
    optional    string    query    **Definition**
    Vulnerability type.
    **Constraints**
    N/A
    **Range**
      - **linux_vul**: Linux vulnerabilities
      - **windows_vul**: Windows vulnerabilities
      - **web_cms**: Web-CMS vulnerabilities
    - **app_vul**: application vulnerabilities
    
    **Default Value**
    linux_vul
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListVulWhiteListVulOptions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListVulWhiteListVulOptions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "image_type": "value",
    "limit": 1,
    "offset": 1,
    "vul_name": "value",
    "vul_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListVulWhiteListVulOptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].vul_id
    string    **Definition**
    Vulnerability ID.
    **Range**
    The value contains 0 to 256 characters.
  data_list.[N].vul_name
    string    **Definition**
    Vulnerability name.
    **Range**
    The value contains 0 to 256 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "vul_id": "ELSA-2022-5095",
      "vul_name": "ELSA-2022-5095 - grub2, mokutil, shim, and shim-unsigned-x64 security update"
    },
    {
      "vul_id": "KYSA-202109-1001",
      "vul_name": "KYSA-202109-1001 Hunspell Vulnerability"
    },
    {
      "vul_id": "RHSA-2022:5095",
      "vul_name": "RHSA-2022:5095 Red Hat Security Advisory: grub2, mokutil, shim, and shim-unsigned-x64 security update"
    },
    {
      "vul_id": "RHSA-2022:5096",
      "vul_name": "RHSA-2022:5096 Red Hat Security Advisory: grub2, mokutil, shim, and shim-unsigned-x64 security update"
    }
  ],
  "total_num": 4
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
