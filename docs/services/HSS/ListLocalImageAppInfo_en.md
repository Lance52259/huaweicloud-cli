# ListLocalImageAppInfo

This API is used to query software information of local images.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/local/apps`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_id
    required    string    query    **Definition**
    Image ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --app_name
    optional    string    query    **Definition**
    Filter and query software names (fuzzy match is supported).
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

Run `hcloud HSS ListLocalImageAppInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListLocalImageAppInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "enterprise_project_id": "value",
    "image_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListLocalImageAppInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    - **true**: yes.
    **Range**
    Minimum value: 0; maximum value: 2,147,483,547
  data_list.[N].app_name
    string    **Definition**
    Software Name
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].app_type
    string    **Definition**
    Software Type
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].app_version
    string    **Definition**
    Software Version
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].vul_num
    integer    **Definition**
    Total number of vulnerabilities.
    **Range**
    The value range is 0 to 20,000.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "app_name": "acl",
      "app_type": "RPM",
      "app_version": "2.2.53-7.h1.eulerosv2r9.x86_64",
      "vul_num": 0
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
