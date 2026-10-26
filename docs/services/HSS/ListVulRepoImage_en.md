# ListVulRepoImage

This API is used to fetch details about which images in a repository are affected by a vulnerability.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/{{vul_id}}/images`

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
  --vul_id
    required    string    path    **Definition**
    Vulnerability ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 65,535 characters.
    **Default Value**
    N/A
  --app_name
    optional    string    query    **Definition**
    Software Name
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 65,535 characters.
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
    The value can contain 0 to 65,535 characters.
    **Default Value**
    N/A
  --image_name
    optional    string    query    **Definition**
    Image name, which supports fuzzy match.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListVulRepoImage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListVulRepoImage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "vul_id": "value"
  },
  "query": {
    "app_name": "value",
    "enterprise_project_id": "value",
    "image_id": "value",
    "image_name": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListVulRepoImage --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].namespace
    string    **Definition**
    Organization
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].image_id
    string    **Definition**
    Image ID.
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].image_name
    string    **Definition**
    Image
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].app_name
    string    **Definition**
    Application name
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].version
    string    **Definition**
    Version Information
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].tag_count
    integer    **Definition**
    Number of image tags.
    **Range**
    The value ranges from 0 to 65,535.
  data_list.[N].image_type
    string    **Definition**
    Image type.
    **Range**
    - **private_image**: private image repository
    - **shared_image**: shared image repository
  data_list.[N].data_list.[N].tag_id
    string    **Definition**
    Version ID.
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].data_list.[N].tag_name
    string    **Definition**
    Version name
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].data_list.[N].size
    integer    **Definition**
    Version Size
    **Range**
    Minimum value: 0; maximum value: 2,147,483,547
  data_list.[N].data_list.[N].app_name
    string    **Definition**
    Version app name.
    **Range**
    The value can contain 0 to 65,535 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "app_name": "binutils",
      "data_list": [
        {
          "app_name": "binutils",
          "size": 2547,
          "tag_id": "1234567",
          "tag_name": "v1.0"
        }
      ],
      "image_id": "12345434445",
      "image_name": "performance_test",
      "image_type": "private_image",
      "namespace": "aaa",
      "tag_count": 1,
      "version": "v1.0"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
