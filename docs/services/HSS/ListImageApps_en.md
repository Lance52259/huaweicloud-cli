# ListImageApps

This API is used to query the image software list. For a CI/CD image, only the **image_id** parameter needs to be specified. The organization name, image name, and image tag are not required. For other image types, the organization name, image name, and image tag are mandatory.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/{{image_id}}/apps`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_id
    required    string    path    **Definition**
    Image ID.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 65535 characters
    **Default Value**
    N/A
  --image_type
    required    string    query    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    Image type. Its value can be:
    - **private_image**: private image repository
    - **shared_image**: shared image repository
    - **instance_image**: enterprise image
    - **cicd **: CI/CD image
    - **harbor**: Harbor repository image
    **Default Value**
    N/A
  --app_name
    optional    string    query    **Definition**
    Filter and query software names (fuzzy match is supported).
    **Constraints**
    N/A
    **Range**
    Length: 0 to 65535 characters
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
    Image name.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 65535 characters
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
    Length: 0 to 65535 characters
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
  --tag_name
    optional    string    query    **Definition**
    Image tag name
    **Constraints**
    N/A
    **Range**
    Length: 0 to 65535 characters
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListImageApps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListImageApps --skeleton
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
    "app_name": "value",
    "enterprise_project_id": "value",
    "image_name": "value",
    "image_type": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "tag_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListImageApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].app_name
    string    **Definition**
    Software name.
    **Range**
    Length: 0 to 64 characters
  data_list.[N].app_type
    string    **Definition**
    Software type.
    **Range**
    Length: 0 to 64 characters
  data_list.[N].app_version
    string    **Definition**
    Software version.
    **Range**
    Length: 0 to 128 characters
  data_list.[N].vul_num
    integer    **Definition**
    Number of software vulnerabilities
    **Range**
    Minimum value: 0; maximum value: 2147483647
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "app_name": "acl",
      "app_type": "rpm",
      "app_version": "2.2.53-7.h1.eulerosv2r9",
      "vul_num": 0
    },
    {
      "app_name": "attr",
      "app_type": "rpm",
      "app_version": "2.4.48-12.eulerosv2r9",
      "vul_num": 0
    },
    {
      "app_name": "audit",
      "app_type": "rpm",
      "app_version": "3.0-5.h7.eulerosv2r9",
      "vul_num": 0
    },
    {
      "app_name": "audit-libs",
      "app_type": "rpm",
      "app_version": "3.0-5.h7.eulerosv2r9",
      "vul_num": 0
    },
    {
      "app_name": "basesystem",
      "app_type": "rpm",
      "app_version": "12-1.eulerosv2r9",
      "vul_num": 0
    },
    {
      "app_name": "bash",
      "app_type": "rpm",
      "app_version": "5.0-12.h5.eulerosv2r9",
      "vul_num": 0
    },
    {
      "app_name": "brotli",
      "app_type": "rpm",
      "app_version": "1.0.7-2.h2.eulerosv2r9",
      "vul_num": 0
    },
    {
      "app_name": "bzip2",
      "app_type": "rpm",
      "app_version": "1.0.8-3.h1.r1.eulerosv2r9",
      "vul_num": 0
    },
    {
      "app_name": "ca-certificates",
      "app_type": "rpm",
      "app_version": "2020.2.40-1.h8.eulerosv2r9",
      "vul_num": 0
    },
    {
      "app_name": "chkconfig",
      "app_type": "rpm",
      "app_version": "1.10-8.h1.eulerosv2r9",
      "vul_num": 0
    }
  ],
  "total_num": 195
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
