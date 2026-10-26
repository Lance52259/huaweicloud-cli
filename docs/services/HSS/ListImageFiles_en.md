# ListImageFiles

This API is used to query the image file list. For a CI/CD image, only the **image_id** parameter needs to be specified. The organization name, image name, and image tag are not required. For other image types, the organization name, image name, and image tag are mandatory.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/{{image_id}}/files`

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
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --image_type
    required    string    query    **Definition**
    Image type.
    **Range**
      - private_image: private image repository
      - shared_image: shared image repository
      - **instance_image**: enterprise image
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
  --file_name
    optional    string    query    **Definition**
    Filter and query file names (fuzzy match is supported).
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --image_name
    optional    string    query    **Definition**
    Image
    **Range**
    The value can contain 0 to 256 characters.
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
    **Range**
    The value can contain 0 to 256 characters.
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
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListImageFiles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListImageFiles --skeleton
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
    "file_name": "value",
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
hcloud HSS ListImageFiles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    - **true**: yes.
    **Range**
    1 to 65,535 characters
  data_list.[N].file_name
    string    **Definition**
    File name.
    **Range**
    The value contains 1 to 256 characters.
  data_list.[N].file_path
    string    **Definition**
    File path.
    **Range**
    The value contains 1 to 256 characters.
  data_list.[N].size
    integer    **Definition**
    File size
    **Range**
    Minimum value: 0; maximum value: 2,147,483,547
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "file_name": "ld.gold",
      "file_path": "/usr/bin/",
      "size": 5354296
    },
    {
      "file_name": "dwp",
      "file_path": "/usr/bin/",
      "size": 3178200
    },
    {
      "file_name": "libcrypto.so.1.0.2k",
      "file_path": "/usr/lib64/",
      "size": 2513000
    },
    {
      "file_name": "libc-2.17.so",
      "file_path": "/usr/lib64/",
      "size": 2151672
    },
    {
      "file_name": "libdb-5.3.so",
      "file_path": "/usr/lib64/",
      "size": 1850464
    },
    {
      "file_name": "libpython2.7.so.1.0",
      "file_path": "/usr/lib64/",
      "size": 1847496
    },
    {
      "file_name": "libgio-2.0.so.0.5600.1",
      "file_path": "/usr/lib64/",
      "size": 1722848
    },
    {
      "file_name": "libopcodes-2.27-34.base.el7.so",
      "file_path": "/usr/lib64/",
      "size": 1686744
    },
    {
      "file_name": "systemd",
      "file_path": "/usr/lib/systemd/",
      "size": 1620416
    },
    {
      "file_name": "systemd-analyze",
      "file_path": "/usr/bin/",
      "size": 1550080
    }
  ],
  "total_num": 50
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
