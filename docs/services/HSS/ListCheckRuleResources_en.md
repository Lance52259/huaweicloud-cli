# ListCheckRuleResources

This API is used to list resources affected by a configuration check item.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/baseline/check-rule/resources`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --check_name
    required    string    query    **Definition**
    Configuration check baseline name, for example, SSH, CentOS 7, or Windows.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --check_rule_id
    required    string    query    **Definition**
    Check Item ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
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
    
    **Default Value**
    N/A
  --standard
    required    string    query    **Definition**
    Standard type.
    **Constraints**
    N/A
    **Range**
    - **cn_standard**: DJCP MLPS compliance standard
    - **hw_standard**: Cloud security practice standard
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
  --scan_result
    optional    string    query    **Definition**
    Check result.
    **Constraints**
    N/A
    **Range**
    - **pass**: passed
    - **failed**: failed
    
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud HSS ListCheckRuleResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListCheckRuleResources --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "check_name": "value",
    "check_rule_id": "value",
    "enterprise_project_id": "value",
    "image_type": "value",
    "limit": 1,
    "offset": 1,
    "scan_result": "value",
    "standard": "value",
    "type": "value"
  }
}
```

```bash
hcloud HSS ListCheckRuleResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total amount of image data affected by configuration detection
  data_list.[N].namespace
    string    **Definition**
    Organization name
    **Range**
    The value contains 0 to 64 characters.
  data_list.[N].image_digest
    string    **Definition**
    Image digest.
    **Range**
    The value contains 0 to 128 characters.
  data_list.[N].image_name
    string    **Definition**
    Image name
    **Range**
    The value contains 0 to 128 characters.
  data_list.[N].image_version
    string    **Definition**
    Image version
    **Range**
    The value contains 0 to 128 characters.
  data_list.[N].image_type
    string    **Definition**
    Image type
    **Range**
      - **private_image**
      - **shared_image**
      - **instance_image** (enterprise image)
      - **harbor**
      - **jfrog**
      - **cicd**
  data_list.[N].registry_name
    string    **Definition**
    Image repository name.
    **Range**
    The value contains 0 to 128 characters.
  data_list.[N].image_size
    integer    **Definition**
    Version size.
    **Range**
    Size: 0-2147483547
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "image_digest": "xxx",
      "image_name": "xxx",
      "image_size": 111,
      "image_type": "private_image",
      "image_version": "xxx",
      "namespace": "xxx",
      "registry_name": "xxx"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
