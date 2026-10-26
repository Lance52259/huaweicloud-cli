# ListWebTamperImageOptions

This API is used to query the image options of the container WTP edition.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/webtamper/image-options`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_type
    required    string    query    **Definition**
    Queried image type.
    **Constraints**
    N/A
    **Range**
    - **registry**: repository image
    - **local**: local image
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
    The value can contain 1 to 512 characters.
    **Default Value**
    N/A
  --image_namespace
    optional    string    query    **Definition**
    Organization name of a repository image.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 512 characters.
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
  --registry_name
    optional    string    query    **Definition**
    Repository name of a repository image.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 512 characters.
    **Default Value**
    N/A
  --registry_type
    optional    string    query    **Definition**
    Repository type of a repository image.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 512 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListWebTamperImageOptions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListWebTamperImageOptions --skeleton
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
    "image_namespace": "value",
    "image_type": "value",
    "limit": 1,
    "offset": 1,
    "registry_name": "value",
    "registry_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListWebTamperImageOptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].image_name
    string    **Definition**
    Image
    **Range**
    The value can contain 0 to 512 characters.
  data_list.[N].image_full_name
    string    **Definition**
    Image
    **Range**
    The value can contain 0 to 512 characters.
  data_list.[N].image_id
    string    **Definition**
    Image ID.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].image_version_list.[N]
    array<string>    **Definition**
    Image version
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  data_list.[N].image_namespace
    string    **Definition**
    Organization name of a repository image.
    **Range**
    The value can contain 0 to 512 characters.
  data_list.[N].registry_name
    string    **Definition**
    Image repository name.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].registry_type
    string    **Definition**
    Image repository type.
    **Range**
    - **SwrPrivate**: SWR private repository
    - **SwrShared**: SWR shared repository
    - **SwrEnterprise**: SWR enterprise repository
    - **Harbor**: Harbor repository
    - **Jfrog**: JFrog repository
    - **Other**: other repository
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "image_full_name": "test/test_namespace/test_image",
      "image_id": "xxx-xxx-xxx",
      "image_name": "test_image",
      "image_namespace": "test_namespace",
      "image_version_list": [
        "v1"
      ],
      "registry_name": "test",
      "registry_type": "SwrPrivate"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
