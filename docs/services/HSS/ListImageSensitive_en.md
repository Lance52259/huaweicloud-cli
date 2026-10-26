# ListImageSensitive

This API is used to check sensitive information within an image. To locate a CI/CD image, input its type and ID. For other repositories, specify the image type along with the organization name, image name, and version to find the exact match.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/{{image_id}}/sensitive`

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
  --image_id
    required    string    path    **Definition**
    Image ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --image_type
    required    string    query    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    - **private_image**: SWR private image
    - **shared_image**: SWR shared image
    - **instance_image**: SWR enterprise edition image
    - **cicd **: CI/CD image
    - **harbor**: Harbor repository image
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
  --file_path
    optional    string    query    **Definition**
    File path.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 65,535 characters.
    **Default Value**
    N/A
  --handle_status
    optional    string    query    **Definition**
    Handled or not.
    **Constraints**
    N/A
    **Range**
    - **unhandled**
    - **handled**
    **Default Value**
    N/A
  --image_name
    optional    string    query    **Definition**
    Image
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 65,535 characters.
    **Default Value**
    N/A
  --image_version
    optional    string    query    **Definition**
    Image tag name
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 65,535 characters.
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
  --namespace
    optional    string    query    **Definition**
    Organization
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 65,535 characters.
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
  --severity
    optional    string    query    **Definition**
    Risk level.
    **Constraints**
    N/A
    **Range**
    - **critical**
    - **high**
    - **medium**
    - **low**
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListImageSensitive --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListImageSensitive --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "image_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "file_path": "value",
    "handle_status": "value",
    "image_name": "value",
    "image_type": "value",
    "image_version": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "severity": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListImageSensitive --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].sensitive_info_id
    string    **Definition**
    Sensitive event ID.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].severity
    string    **Definition**
    Risk level.
    **Range**
    - **critical**
    - **high**
    - **medium**
    - **low**
  data_list.[N].name
    string    **Definition**
    Rule name.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].description
    string    **Definition**
    Rule Description
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].position
    string    **Definition**
    Image where a vulnerability exists
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].file_path
    string    **Definition**
    File path.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].content
    string    **Definition**
    Sensitive information
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].latest_scan_time
    integer    **Definition**
    Last detection time, in ms.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].handle_status
    string    **Definition**
    Handled or not.
    **Range**
    - **unhandled**
    - **handled**
  data_list.[N].operate_accept
    string    **Definition**
    Operation type.
    **Range**
    - **ignore**: Ignore
    - **do_not_ignore**: Unignore
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "content": "--****--",
      "description": "PKCS8 private key",
      "file_path": "/home/sensitivecontent.txt",
      "handle_status": "unhandled",
      "latest_scan_time": 1716534069830,
      "name": "PKCS8 private key",
      "operate_accept": "ignore",
      "position": "sha256:2c07d7001e7b2afbe4a270883dfd2c7281f8cfdbe7a43592bae662badd39dfd2",
      "sensitive_info_id": "ee02b282-1cf4-4a6a-ac7f-78b42164bb99",
      "severity": "high"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
