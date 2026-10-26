# ListImageWhiteLists

This API is used to query the image whitelist. Currently, only the vulnerability whitelist is supported.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/whitelists`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --global_image_type
    required    string    query    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    
    - **local**: local image.
    - **registry**: repository image.
    **Default Value**
    N/A
  --type
    required    string    query    **Definition**
    Whitelist type.
    **Constraints**
    N/A
    **Range**
    - **vulnerability**: vulnerability whitelist.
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
  --vul_name
    optional    string    query    **Definition**
    Vulnerability name (used only for querying the vulnerability whitelist)
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
    **Default Value**
    N/A
  --vul_type
    optional    string    query    **Definition**
    Vulnerability type (used only for querying the vulnerability whitelist)
    **Constraints**
    N/A
    **Range**
    - **linux_vul**: Linux vulnerability
    - **app_vul**: application vulnerability
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListImageWhiteLists --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListImageWhiteLists --skeleton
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
    "global_image_type": "value",
    "limit": 1,
    "offset": 1,
    "type": "value",
    "vul_name": "value",
    "vul_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListImageWhiteLists --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  data_list.[N].id
    string    **Definition**
    Whitelist ID
    **Range**
    Length: 0 to 64 characters
  data_list.[N].vul_id
    string    **Definition**
    Vulnerability ID (returned only when the vulnerability whitelist is queried)
    **Range**
    Length: 0 to 256 characters
  data_list.[N].vul_name
    string    **Definition**
    Vulnerability name (returned only when the vulnerability whitelist is queried)
    **Range**
    Length: 0 to 256 characters
  data_list.[N].vul_type
    string    **Definition**
    Vulnerability type (returned only when the vulnerability whitelist is queried)
    **Range**
    - **linux_vul**: Linux vulnerability.
    - **app_vul**: application vulnerability.
  data_list.[N].cves.[N].cve_id
    string    **Definition**
    CVE ID
    **Range**
    Length: 0 to 256 characters
  data_list.[N].cves.[N].cvss
    number    **Definition**
    CVE Score
    **Range**
    Value range: 0 to 10
  data_list.[N].rule_type
    string    Whitelist rule type. The options are as follows:
      -all_images: The whitelist applies to all images.
      -specific_image_types: The whitelist applies to specified image types (only to specified repository image types).
      -specific_images: The whitelist applies to specified images.
  data_list.[N].query_info.image_type
    string    **Definition**
    Image type. Use commas (,) to separate multiple types.
    **Range**
    - **private_image**: SWR private image repository.
    - **shared_image**: shared image repository of SWR.
    - **instance_image**: SWR enterprise repository.
    - **harbor**: Harbor repository.
    - **jfrog**: JFrog repository.
  data_list.[N].image_info.[N].id
    integer    **Definition**
    Repository image ID
    **Range**
    Value range: 1 to 9223372036854775807
  data_list.[N].image_info.[N].image_id
    string    **Definition**
    Local image ID.
    **Range**
    Length: 1 to 64 characters
  data_list.[N].image_info.[N].image_name
    string    **Definition**
    Image name.
    **Range**
    Length: 1 to 256 characters
  data_list.[N].description
    string    **Definition**
    Description of a whitelist
    **Range**
    Length: 0 to 1024 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cves": [
        {
          "cve_id": "KYSA-202201-0009",
          "cvss": 7.9
        }
      ],
      "description": "some description",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
      "image_info": [
        {
          "id": 922337,
          "image_id": "image_id",
          "image_name": "image_name"
        }
      ],
      "query_info": null,
      "rule_type": "specific_images",
      "vul_id": "CESA-2011:1777",
      "vul_name": "EulerOS-SA-2020-1102 Moderate: glibc security update",
      "vul_type": "linux_vul"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
