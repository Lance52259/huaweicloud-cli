# ListWebFrameworkStatistics

This API is used to query the number of servers with the web framework.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/statistics/web-framework`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --category
    required    string    query    **Definition**
    Asset Type
    **Constraints**
    N/A
    **Range**
    - **host**: server asset
    - **container**: container asset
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
  --file_name
    optional    string    query    **Definition**
    Framework file name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListWebFrameworkStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListWebFrameworkStatistics --skeleton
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
    "file_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListWebFrameworkStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of web framework statistics.
    **Range**
    Minimum value: 0; maximum value: 10,000
  data_list.[N].file_name
    string    **Definition**
    Web framework file name.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].num
    integer    **Definition**
    Total number of web framework statistics.
    **Range**
    Minimum value:0; maximum value: 300,000
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "file_name": "fastjson-1.2.24.jar",
      "num": 1
    },
    {
      "file_name": "fastjson-1.2.83.jar",
      "num": 1
    },
    {
      "file_name": "freemarker.jar",
      "num": 1
    },
    {
      "file_name": "jackson-core-2.10.3.jar",
      "num": 1
    }
  ],
  "total_num": 12
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
