# ListImageRiskConfigs

Query the image security configuration check result list. Supported check items include the system configuration items and SSH application configuration items of CentOS 7, Debian 10, EulerOS, and Ubuntu 16 images.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/baseline/risk-configs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_type
    required    string    query    **Definition**
    Used to filter the security configuration check results of a specified type of images. Different types of images correspond to different storage locations.
    **Constraints**
    The value must be within the specified range. Otherwise, an empty result will be returned.
    **Range**
    - **private_image**: private image repository
    - **shared_image**: shared image repository
      - **local_image**: local image
    - **instance_image**: enterprise image
    - **registry**: repository image
    - **local**: local image. It is used to query global data.
    **Default Value**
    None
  --check_name
    optional    string    query    **Definition**
    Name of the baseline used in a security configuration check, which is used to filter the detection results of a specified baseline (for example, CentOS 7 or EulerOS).
    **Constraints**
    Only the system baselines listed in the function description (CentOS 7, Debian 10, EulerOS, or Ubuntu16) are supported.
    **Range**
    For details about the supported baseline names, see the function description.
    **Default Value**
    None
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
    Unique ID of an image, which is used to accurately filter the security configuration check results of a specified image. Its priority is higher than that of **image_name+image_version**.
    **Constraints**
    If this parameter is specified, the **image_name** and **image_version** parameters will be ignored and images will be filtered by ID.
    **Range**
    Image ID. The value contains 0 to 128 characters.
    **Default Value**
    None
  --image_name
    optional    string    query    **Definition**
    Image name, which is used to accurately filter the security configuration check results of a specified image.
    **Constraints**
    Fuzzy match is supported. For example, if **euler** is entered, all images whose names contain 'euler' can be matched.
    **Range**
    A string that complies with the naming rules of the image name.
    **Default Value**
    None
  --image_version
    optional    string    query    **Definition**
    Image version, which is used to filter the security configuration check results of the specified image version. This parameter is used together with **image_name**.
    **Constraints**
    This parameter is valid only when **image_name** is specified. Otherwise, the filter criteria do not take effect.
    **Range**
    A string that complies with the naming rules of the image version.
    **Default Value**
    None
  --instance_id
    optional    string    query    **Definition**
    Unique ID of the Huawei Cloud software repository (SWR) enterprise edition instance. It is used to filter the image detection results of a specified enterprise repository instance.
    **Constraints**
    This parameter is valid only when **image_type** is set to **private_image** and the SWR enterprise edition is used. The parameter is invalid for the SWR shared edition and local images.
    **Range**
    ID of the SWR enterprise edition instance.
    **Default Value**
    None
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
    Organization (namespace) name of the image repository, which is used to filter image detection results of a specified organization. This parameter is valid only for private and shared image repositories.
    **Constraints**
    This parameter is valid only when **image_type** is set to **private_image** or **shared_image**.
    **Range**
    A string that complies with the naming rules of the image repository organization.
    **Default Value**
    None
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
    Risk level of the image security configuration check result, which is used to filter the check records of a specified risk level.
    **Constraints**
    The value must be within the specified range. Otherwise, an empty result will be returned.
    **Range**
    - **Security**
    - **Low**
    - **Medium**
    - **High**
    **Default Value**
    None
  --standard
    optional    string    query    **Definition**
    Standard that security configuration check complies with, which is used to filter check results of a specified standard.
    **Constraints**
    The value must be within the specified range. Otherwise, an empty result will be returned.
    **Range**
    - **cn_standard**: DJCP MLPS compliance standard
    - **hw_standard**: Cloud security practice standard
    **Default Value**
    None
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListImageRiskConfigs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListImageRiskConfigs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "check_name": "value",
    "enterprise_project_id": "value",
    "image_id": "value",
    "image_name": "value",
    "image_type": "value",
    "image_version": "value",
    "instance_id": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "severity": "value",
    "standard": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListImageRiskConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of image security configuration check results that meet the filter criteria.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].severity
    string    **Definition**
    Risk level of the image security configuration check result, which is used to filter the check records of a specified risk level.
    **Range**
    - **Security**
    - **Low**
    - **Medium**
    - **High**
  data_list.[N].check_name
    string    **Definition**
    Name of the baseline used in a security configuration check, which is used to filter the detection results of a specified baseline (for example, CentOS 7 or EulerOS).
    **Range**
    For details about the supported baseline names, see the function description.
  data_list.[N].check_type
    string    **Definition**
    Used to distinguish the baseline type.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].standard
    string    **Definition**
    Standard that security configuration check complies with, which is used to filter check results of a specified standard.
    **Constraints**
    The value must be within the specified range. Otherwise, an empty result will be returned.
    **Range**
    - **cn_standard**: DJCP MLPS compliance standard
    - **hw_standard**: Cloud security practice standard
  data_list.[N].check_rule_num
    integer    **Definition**
    Total number of check items in the security configuration check corresponding to the baseline.
    **Range**
    Value range: 0 to 2,097,152
  data_list.[N].failed_rule_num
    integer    **Definition**
    Number of check items that failed the baseline check (that is, insecure items).
    **Range**
    Value range: 0 to 2,097,152
  data_list.[N].check_type_desc
    string    **Definition**
    Detailed description of a baseline, including the baseline detection purpose and application scenarios.
    **Range**
    The value can contain 0 to 65,534 characters, including Chinese characters, letters, numbers, common punctuations, and spaces.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "check_name": "CentOS 7",
      "check_rule_num": 3,
      "check_type": "CentOS 7",
      "check_type_desc": "This document focuses on XXX.",
      "failed_rule_num": 0,
      "severity": "Low",
      "standard": "cn_standard"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
