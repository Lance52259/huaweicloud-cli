# ListGlobalImageApps

This API is used to obtain software information from an image.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/apps`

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
  --app_name
    optional    string    query    **Definition**
    Software Name
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 32 characters.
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
  --image_type
    optional    string    query    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    - **local_image**: local image
    - **registry**: repository image
    - **cicd **: CI/CD image
    **Default Value**
    N/A
  --is_compliant
    optional    boolean    query    **Definition**
    Whether the data is regulation-compliant. Only **false** is supported.
    **Constraints**
    N/A
    **Range**
    - **true**: yes.
    - **false**: no.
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

Run `hcloud HSS ListGlobalImageApps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListGlobalImageApps --skeleton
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
    "image_type": "value",
    "is_compliant": true,
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListGlobalImageApps --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].app_name
    string    **Definition**
    Software name.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].app_type
    string    **Definition**
    Software type.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].app_version
    string    **Definition**
    Software version.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].vul_num
    integer    **Definition**
    Total number of vulnerabilities.
    **Range**
    The value range is 0 to 20,000.
  data_list.[N].app_path
    string    **Definition**
    Software path.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].layer_digest
    string    **Definition**
    Layer digest.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].is_compliant
    boolean    **Definition**
    Whether the item is compliant. **false** indicates non-compliant.
    **Range**
    - **true**: yes.
    - **false**: no.
  data_list.[N].latest_scan_time
    integer    **Definition**
    Last detection time, in ms.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].image_type
    string    **Definition**
    Repository image type. The options are as follows:
    **Range**
    - **SwrPrivate**: SWR private image
    - **SwrShared**: SWR shared repository
    - **SwrEnterprise**: SWR enterprise repository
    - **Harbor**: Harbor repository
    - **Jfrog**: JFrog repository
    - **Other**: other repository
  data_list.[N].namespace
    string    **Definition**
    Organization name.
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].image_name
    string    **Definition**
    Image name.
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].image_version
    string    **Definition**
    Image tag name
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].image_id
    string    **Definition**
    Image ID.
    **Range**
    The value can contain 0 to 65,535 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "app_name": "acl",
      "app_path": "/usr",
      "app_type": "RPM",
      "app_version": "2.2.53-7.h1.eulerosv2r9.x86_64",
      "layer_digest": "sha256:bbfa5775dc0658fde7d5e85d6cb7646f106fa04de36e142653f237eefd120b4f",
      "vul_num": 0
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
