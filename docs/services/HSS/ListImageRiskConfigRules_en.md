# ListImageRiskConfigRules

This API is used to query the check item list of a specified security configuration item of an image.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/baseline/risk-configs/{{check_name}}/rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    Region ID
  --check_name
    required    string    path    Baseline name
  --image_type
    required    string    query    Image type. The options are as follows:
      - private_image: private image repository
      - shared_image: shared image repository
      - local_image: local image
      - instance_image: enterprise image
  --standard
    required    string    query    Standard type. Its value can be:
      - cn_standard: DJCP MLPS compliance standard
      - hw_standard: Cloud security practice standard
  --check_rule_name
    optional    string    query    Check item name. Fuzzy match is supported.
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that a server belongs.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --image_id
    optional    string    query    Image ID
  --image_name
    optional    string    query    Image name
  --image_version
    optional    string    query    Image tag name
  --instance_id
    optional    string    query    Enterprise repository instance ID. This API is not required for SWR shared edition.
  --limit
    optional    integer    query    Number of records on each page
  --namespace
    optional    string    query    Specifies the organization name. If no image information is available, all images are queried.
  --offset
    optional    integer    query    Offset, which specifies the start position of the record to be returned.
  --result_type
    optional    string    query    Result type. Its value can be:
    - **pass**: passed
    - **failed**: failed
  --severity
    optional    string    query    Risk level. Its value can be:
      - Security
      - Low
      - Medium
      - High
      - Critical
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListImageRiskConfigRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListImageRiskConfigRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "check_name": "value",
    "project_id": "value"
  },
  "query": {
    "check_rule_name": "value",
    "enterprise_project_id": "value",
    "image_id": "value",
    "image_name": "value",
    "image_type": "value",
    "image_version": "value",
    "instance_id": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "result_type": "value",
    "severity": "value",
    "standard": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListImageRiskConfigRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total risks
  data_list.[N].severity
    string    Risk level. Its value can be:
      - Security
      - Low
      - Medium
      - High
  data_list.[N].check_name
    string    Baseline name
  data_list.[N].check_type
    string    **Definition**
    Baseline type. The values for **check_type** and **check_name** are the same for Linux servers. For example, they can both be set to **SSH** or **CentOS 7**. For Windows servers, the values for **check_type** and **check_name** are different. For example, **check_type** can be set to **Windows Server 2019 R2** or **Windows Server 2016 R2**.
    **Constraints**
    N/A
    **Range**
    The value of **check_type** can be obtained from the data returned by the API **/v5/{project_id}/baseline/risk-configs**.
    **Default Value**
    N/A
  data_list.[N].standard
    string    Standard type. Its value can be:
      - cn_standard: DJCP MLPS compliance standard
      - hw_standard: Cloud security practice standard
  data_list.[N].check_rule_name
    string    Check items
  data_list.[N].check_rule_id
    string    Check item ID
  data_list.[N].scan_result
    string    Check result. The options are as follows:
      - **pass**
      - **failed**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "check_name": "CentOS 7",
      "check_rule_id": "1.1",
      "check_rule_name": "Rule: Password locking policy.",
      "check_type": "CentOS 7",
      "scan_result": "failed",
      "severity": "High",
      "standard": "hw_standard"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
