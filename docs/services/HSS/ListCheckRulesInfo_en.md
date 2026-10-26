# ListCheckRulesInfo

This API is used to obtain baseline check configuration information.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/baseline/check-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_type
    required    string    query    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    - **cicd **: CI/CD image
    - **registry**: repository image
    
    **Default Value**
    N/A
  --type
    required    string    query    **Definition**
    Type.
    **Constraints**
    N/A
    **Range**
    - **image**: image
    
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
  --image_name
    optional    string    query    **Definition**
    Image name.
    **Constraints**
    N/A
    **Range**
    The string can contain 0 to 65535 characters.
    **Default Value**
    N/A
  --image_version
    optional    string    query    **Definition**
    Image tag name.
    **Constraints**
    N/A
    **Range**
    The string can contain 0 to 65535 characters.
    **Default Value**
    N/A
  --instance_id
    optional    string    query    **Definition**
    Enterprise repository instance ID. This API is not required for the SWR shared edition.
    **Constraints**
    N/A
    **Range**
    The string can contain 0 to 128 characters.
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
    Organization name.
    **Constraints**
    N/A
    **Range**
    The string can contain 0 to 65535 characters.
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
  --scan_result
    optional    string    query    **Definition**
    Check result.
    **Constraints**
    N/A
    **Range**
      - **pass**
      - **failed**
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListCheckRulesInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListCheckRulesInfo --skeleton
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
    "image_name": "value",
    "image_type": "value",
    "image_version": "value",
    "instance_id": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "scan_result": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListCheckRulesInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Minimum value: 0; maximum value: 2,147,483,547
  data_list.[N].severity
    string    **Definition**
    Severity
    **Range**
      - Security
      - Low
      - Medium
      - High
  data_list.[N].check_name
    string    **Definition**
    Baseline name
    **Range**
    The value contains 0 to 256 characters.
  data_list.[N].check_type
    string    **Definition**
    Baseline type
    **Range**
    The value contains 0 to 256 characters.
  data_list.[N].standard
    string    **Definition**
    Standard type.
    **Range**
      - cn_standard: DJCP MLPS compliance standard
      - hw_standard: Huawei standard
      - qt_standard: Qingteng standard
  data_list.[N].check_type_desc
    string    **Definition**
    Baseline description
    **Range**
    The value contains 0 to 65,534 characters.
  data_list.[N].check_rule_name
    string    **Definition**
    Check items
    **Range**
    The value contains 0 to 2,048 characters.
  data_list.[N].check_rule_id
    string    **Definition**
    Check Item ID
    **Range**
    The value contains 0 to 128 characters.
  data_list.[N].scan_result
    string    **Definition**
    Detection result
    **Range**
      - pass
      - failed
  data_list.[N].latest_scan_time
    integer    **Definition**
    Last detection time, in ms.
    **Range**
    0 to 9223372036854775807
  data_list.[N].image_num
    integer    **Definition**
    Number of affected images, that is, the number of images for which the current baseline detection is performed
    **Range**
    0 to 2097152
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "check_name": "xxx",
      "check_rule_id": "xxx",
      "check_rule_name": "xxx",
      "check_type": "xxx",
      "check_type_desc": "xxx",
      "image_num": 11,
      "latest_scan_time": 253,
      "scan_result": "pass",
      "severity": "High",
      "standard": "hw_standard"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
