# ListImageBuildCommandRisks

This API is used to obtain risk information about an image build command.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/build-command-risks`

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
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --image_type
    required    string    query    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    - **cicd **: CI/CD image
    - **registry**: repository image
    The value can contain 1 to 32 characters.
    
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
  --image_id
    optional    string    query    **Definition**
    Image ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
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
  --risk_level
    optional    string    query    **Definition**
    Risk level.
    **Constraints**
    N/A
    **Range**
    - **critical**
    - **high**
    - **medium**
    - **low**
    The value can contain 1 to 64 characters.
    
    **Default Value**
    N/A
  --risk_name
    optional    string    query    **Definition**
    Risk Name
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 512 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListImageBuildCommandRisks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListImageBuildCommandRisks --skeleton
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
    "image_id": "value",
    "image_type": "value",
    "limit": 1,
    "offset": 1,
    "risk_level": "value",
    "risk_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListImageBuildCommandRisks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number
    **Range**
    0 to 2,147,483,547
  data_list.[N].latest_scan_time
    integer    **Definition**
    Last detection time, in ms.
    **Range**
    0 to 9223372036854775807
  data_list.[N].image_num
    integer    **Definition**
    Number of affected images, that is, the number of images for which the current build instruction is executed.
    **Range**
    0 to 2097152
  data_list.[N].risk_id
    string    **Definition**
    Risk ID
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].rule_id
    string    **Definition**
    Risk detection rule ID.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].risk_name
    string    **Definition**
    Risk Name
    **Range**
    The value can contain 1 to 512 characters.
  data_list.[N].risk_level
    string    **Definition**
    Risk level.
    **Range**
    - **critical**
    - **high**
    - **medium**
    - **low**
  data_list.[N].description
    string    **Definition**
    Risk
    **Range**
    The value can contain 0 to 65,534 characters.
  data_list.[N].image_type
    string    **Definition**
    Image type.
    **Range**
    The value can contain 1 to 32 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "description": "Running containers with 'root' user can lead to a container escape situation. It is a best practice to run containers as non-root users, which can be done by adding a 'USER' statement to the Dockerfile.",
      "image_num": 1,
      "image_type": "registry",
      "latest_scan_time": 1691748641788,
      "risk_id": "ea967dad-f4bf-4dd1-8900-d15cc6025fa8",
      "risk_level": "high",
      "risk_name": "Image user should not be 'root'",
      "rule_id": "DS002"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
