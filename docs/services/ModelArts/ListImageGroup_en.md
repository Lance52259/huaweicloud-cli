# ListImageGroup

This API is used to obtain the overview of user image information. Image names are used for aggregation. 
This API applies to the following scenario: When you need to manage multiple images or learn basic information about each image, you can use this API to obtain the image list and overview information. Before using this API, ensure that you have the image management permission and the image exists. After a query operation is complete, you can obtain a list of all images. Details about the images can be obtained, including the image name, version, and status. If the image does not exist or you do not have the access permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/images/group`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**: Number of image instances displayed on each page.
    **Constraints**: N/A
    **Range**: Positive integers
    **Default Value**: **200**
  --name
    optional    string    query    **Description**: Image name
    **Constraints**: N/A
    **Range**: The name can contain a maximum of 512 characters. Lowercase letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
    **Default Value**: N/A
  --name_fuzzy_match
    optional    boolean    query    **Definition**: Whether the image name is used for fuzzy match
    **Constraints**: N/A
    **Range**: The value is of the Boolean type.
    - **true**: Fuzzy match is supported.
    - **false**: Fuzzy match is not supported.
    
    **Default Value**: **true**
  --namespace
    optional    string    query    **Definition**: Organization to which the image belongs. You can create and view an organization on the **Organization Management** page of the SWR console.
    **Constraints**: N/A
    **Range**: The value can contain a maximum of 64 characters and must start with a lowercase letter. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
    **Default Value**: N/A
  --offset
    optional    integer    query    **Definition**: Start offset of the records on each page.
    **Constraints**: N/A
    **Range**: Non-negative integers
    **Default Value**: **0**
  --swr_instance_id
    optional    string    query    **Definition**: Enterprise edition SWR repository ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --type
    optional    string    query    **Definition**: Image type
    **Constraints**: N/A
    **Range**: Enums:
    - **BUILD_IN**: built-in system image
    - **DEDICATED**: image you have saved
    
    **Default Value**: N/A
  --workspace_id
    optional    string    query    **Definition**: Workspace ID. If no workspaces are available, the default value is **0**. If a workspace is created and used, use the actual value. [For details about how to obtain the ID, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc,hk) 
    **Constraints**: N/A
    **Range**: This value contains 0 or 32 characters. Only digits (0 to 9) or lowercase letters (a to z) are allowed.
    **Default Value**: **0**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListImageGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListImageGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "name_fuzzy_match": true,
    "namespace": "value",
    "offset": 1,
    "swr_instance_id": "value",
    "type": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListImageGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  current
    integer    **Definition**: Current page number.
    **Range**: Positive integers
  data.[N].name
    string    **Definition**: Image name.
    **Range**: N/A
  data.[N].create_at
    integer    **Definition**: UTC time when the image is created, accurate to millisecond.
    **Range**: N/A
  data.[N].namespace
    string    **Definition**: SWR organization to which the image belongs.
    **Range**: N/A
  data.[N].update_at
    integer    **Definition**: Time (UTC) when the image was last updated, accurate to millisecond.
    **Range**: N/A
  data.[N].version_count
    integer    **Definition**: Number of image versions.
    **Range**: N/A
  data.[N].description
    string    **Definition**: Image description.
    **Range**: N/A
  data.[N].read_me
    string    **Definition**: Image guide.
    **Range**: N/A
  data.[N].icon_name
    string    **Definition**: Image icon name.
    **Range**: N/A
  data.[N].id
    string    **Definition**: Image id.
    **Range**: N/A
  data.[N].swr_instance_name
    string    **Definition**: Image repository name of the SWR enterprise edition.
    **Range**: N/A
  data.[N].swr_instance_id
    string    **Definition**: Image repository ID of the SWR enterprise edition.
    **Range**: N/A
  pages
    integer    **Definition**: Total number of pages.
    **Range**: Positive integers
  size
    integer    **Definition**: Number of records on each page
    **Range**: Positive integers
  total
    integer    **Definition**: Total number of records.
    **Range**: Non-negative integers
  is_swr_enterprise
    boolean    **Definition**: Does the current account have an SWR enterprise edition image?
    **Range**: Boolean Type
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current": 1,
  "data": [
    {
      "create_at": 1652878011643,
      "name": "123",
      "namespace": "cnnorth7-infer-model-dev",
      "update_at": 1652878531791,
      "version_count": 1
    },
    {
      "create_at": 1671708630448,
      "name": "pytorch_1_8",
      "namespace": "op_svc_modelarts_container2",
      "update_at": 1671708630448,
      "version_count": 1
    },
    {
      "create_at": 1671093486722,
      "name": "mock-service-python",
      "namespace": "mock-service1",
      "update_at": 1671093486722,
      "version_count": 1
    }
  ],
  "pages": 1,
  "size": 3,
  "total": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
