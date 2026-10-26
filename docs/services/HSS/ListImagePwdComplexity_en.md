# ListImagePwdComplexity

This API is used to generate reports on password complexity policy detection for images. Identify CI/CD images by speciying their type and ID. For other types of repositories, specify other parameters like organization name, image name, and version.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/baseline/password-complexity`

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
  --image_name
    optional    string    query    **Definition**
    Image
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 65,535 characters.
    **Default Value**
    N/A
  --image_type
    optional    string    query    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    - **private_image**: private image repository
    - **shared_image**: shared image repository
      - **instance_image**: enterprise image
    - **cicd **: CI/CD image
    - **harbor**: Harbor repository image
    - **registry**: repository image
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
  --instance_id
    optional    string    query    **Definition**
    Enterprise repository instance ID. This API is not required for the SWR shared edition.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListImagePwdComplexity --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListImagePwdComplexity --skeleton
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
    "image_name": "value",
    "image_type": "value",
    "image_version": "value",
    "instance_id": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListImagePwdComplexity --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of records.
    **Range**
    Minimum value: 0; maximum value: 2,147,483,647
  data_list.[N].image_id
    string    **Definition**
    Image ID.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].namespace
    string    **Definition**
    Organization name. This parameter is available only for private and shared images.
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].image_name
    string    **Definition**
    Image
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].image_version
    string    **Definition**
    Image tag name
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].image_type
    string    **Definition**
    Repository image type.
    **Range**
    - **private_image**: private image repository
    - **shared_image**: shared image repository
    - **instance_image**: enterprise image
    - **cicd **: CI/CD image
    - **harbor**: Harbor repository image
    - **registry**: repository image
  data_list.[N].latest_scan_time
    integer    **Definition**
    Last detection time, in ms.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].min_length
    boolean    **Definition**
    Minimum password length
    **Range**
    - **true**: yes.
    - **false**: no.
  data_list.[N].uppercase_letter
    boolean    **Definition**
    Uppercase letters
    **Range**
    - **true**: yes.
    - **false**: no.
  data_list.[N].lowercase_letter
    boolean    **Definition**
    Lowercase letters
    **Range**
    - **true**: yes.
    - **false**: no.
  data_list.[N].number
    boolean    **Definition**
    Digits
    **Range**
    - **true**: yes.
    - **false**: no.
  data_list.[N].special_character
    boolean    **Definition**
    Special character.
    **Range**
    - **true**: yes.
    - **false**: no.
  data_list.[N].suggestion
    string    **Definition**
    Modification suggestion.
    **Range**
    The value can contain 0 to 65,534 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "image_id": "xxx-xxx-xxx",
      "image_name": "webshell-ljx",
      "image_type": "private_image",
      "image_version": "v1",
      "latest_scan_time": 1736476402048,
      "lowercase_letter": false,
      "min_length": false,
      "namespace": "glz",
      "number": false,
      "special_character": false,
      "suggestion": "It is recommended that a password contain at least eight characters, including uppercase letters, lowercase letters, numbers, and special characters.",
      "uppercase_letter": false
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
