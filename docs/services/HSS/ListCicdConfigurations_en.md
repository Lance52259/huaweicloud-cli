# ListCicdConfigurations

This API is used to query the CI/CD configuration list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/cicd/configurations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cicd_id
    optional    string    query    **Definition**
    CI/CD identifier.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    
    **Default Value**
    N/A
  --cicd_name
    optional    string    query    **Definition**
    CI/CD name.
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

Run `hcloud HSS ListCicdConfigurations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListCicdConfigurations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cicd_id": "value",
    "cicd_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListCicdConfigurations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].cicd_id
    string    **Definition**
    CI/CD identifier.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    
    **Default Value**
    N/A
  data_list.[N].cicd_name
    string    **Definition**
    CI/CD name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    
    **Default Value**
    N/A
  data_list.[N].associated_images_num
    integer    **Definition**
    Number of associated images to be scanned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,147,483,647.
    
    **Default Value**
    N/A
  data_list.[N].associated_config_num
    integer    **Definition**
    Number of associated settings to be scanned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,147,483,647.
    
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "associated_config_num": 1,
      "associated_images_num": 5,
      "cicd_id": "XXX",
      "cicd_name": "test"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
