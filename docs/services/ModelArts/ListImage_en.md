# ListImage

This API is used to query all images by page based on specified conditions. 
This API applies to the following scenarios: When you need to search for a specific image, manage the image repository, or select an appropriate image version for deployment, you can use this API to obtain the image list that meets the conditions. Before using this API, ensure that there is an image repository and you have the access permission. After a query operation is complete, you can obtain an image list that meets the search criteria. Details about the images can be obtained, including the image ID, name, version, type, status, size, and creation time. If there is no image repository, you have no access permission, or the search criteria are incorrect, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/images`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Description**: Number of image instances displayed on each page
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
    optional    integer    query    **Definition**: Start offset of the records on each page
    **Constraints**: N/A
    **Range**: Non-negative integers
    **Default Value**: **0**
  --service_type
    optional    string    query    **Definition**: Supported image types
    **Constraints**: N/A
    **Range**: Enums:
    - **COMMON**: common image
    - **INFERENCE**: image used for inference
    - **TRAIN**: image used for training
    - **DEV**: image used for development and debugging
    - **UNKNOWN**: image whose supported services are not specified
    
    **Default Value**: **UNKNOWN**
  --show_name
    optional    string    query    **Definition**: Image name.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --show_tag
    optional    string    query    **Definition**: Image tag.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --sort_dir
    optional    string    query    **Definition**: Instance sorting mode
    **Constraints**: N/A
    **Range**: Enums:
    - **ASC**: ascending order
    - **DESC**: descending order
    
    **Default Value**: **DESC**
  --sort_key
    optional    string    query    **Definition**: Sorting field. Separate multiple fields with commas (,).
    **Constraints**: N/A
    **Range**: The value can contain a maximum of 128 characters. Letters, digits, hyphens (-), underscores (_), and commas (,) are allowed.
    **Default Value**: N/A
  --type
    optional    string    query    **Definition**: Image type
    **Constraints**: N/A
    **Range**: Enums:
    - **BUILD_IN**: built-in system image
    - **DEDICATED**: image you have saved
    
    **Default Value**: **BUILD_IN**
  --workspace_id
    optional    string    query    **Definition**: Workspace ID. If no workspaces are available, the default value is **0**. If a workspace is created and used, use the actual value.
    **Constraints**: N/A
    **Range**: This value contains 0 or 32 characters. Only digits (0 to 9) or lowercase letters (a to z) are allowed.
    **Default Value**: **0**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListImage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListImage --skeleton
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
    "service_type": "value",
    "show_name": "value",
    "show_tag": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "type": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  current
    integer    **Definition**: Current page number.
    **Range**: Positive integers
  data.[N].arch
    string    **Definition**: Processor architecture supported by the image.
    **Range**:
    - **X86_64**: x86 architecture
    - **AARCH64**: Arm architecture
  data.[N].create_at
    integer    **Definition**: UTC time when the image is created, accurate to millisecond.
    **Range**: N/A
  data.[N].description
    string    **Definition**: Image description with a maximum of 512 characters.
    **Range**: N/A
  data.[N].dev_services.[N]
    array<string>    **Definition**: Services supported by the image. **Range**:
    - **NOTEBOOK**: You can access a notebook instance using HTTPS.
    - **SSH**: You can remotely access a notebook instance from a local IDE through SSH.
  data.[N].id
    string    **Definition**: ID of the image used for creating notebook instances. The ID is in Universally Unique Identifier (UUID) format. For details, see [Querying Supported Images](ListImage.xml).
    **Range**: N/A
  data.[N].name
    string    **Definition**: Image name.
    **Range**: The name can contain a maximum of 512 characters. Lowercase letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
  data.[N].namespace
    string    **Definition**: Organization to which the image belongs. You can create and view an organization on the **Organization Management** page of the SWR console.
    **Range**: N/A
  data.[N].origin
    string    **Definition**: Image source.
    **Range**:
    - **CUSTOMIZE**: custom image
    - **IMAGE_SAVE**: image saved by a notebook instance
  data.[N].resource_categories.[N]
    array<string>    **Definition**: Flavors supported by the image. **Range**:
    - **CPU**
    - **GPU**
    - [**ASCEND**](tag:hc,hk,fcs_super)
  data.[N].service_type
    string    **Definition**: Supported image types.
    **Range**:
    - **COMMON**: common image
    - **INFERENCE**: image used for inference
    - **TRAIN**: image used for training
    - **DEV**: image used for development and debugging
    - **UNKNOWN**: image whose supported services are not specified
  data.[N].size
    integer    **Definition**: Image size, in KB.
    **Range**: N/A
  data.[N].status
    string    **Definition**: Image status.
    **Range**:
    - **INIT**: The image is being initialized.
    - **CREATING**: The image is being saved. In this case, the notebook instance is unavailable.
    - **CREATE_FAILED**: Saving the image failed.
    - **ERROR**: An error occurs.
    - **DELETED**: The image has been deleted.
    - **ACTIVE**: The image has been saved, which you can view on the SWR console and use to create notebook instances.
  data.[N].status_message
    string    **Definition**: Build information during image saving.
    **Range**: N/A
  data.[N].swr_path
    string    **Definition**: SWR image path.
    **Range**: N/A
  data.[N].tag
    string    **Definition**: Image tag.
    **Range**: N/A
  data.[N].type
    string    **Definition**: Image type.
    **Range**:
    - **BUILD_IN**: built-in system image
    - **DEDICATED**: image you have saved
  data.[N].update_at
    integer    **Definition**: Time (UTC) when the image was last updated, accurate to millisecond.
    **Range**: N/A
  data.[N].visibility
    string    **Definition**: Image visibility.
    **Range**:
    - **PRIVATE**: private image
    - **PUBLIC**: All users can perform read-only operations based on **image_id**.
  data.[N].workspace_id
    string    **Definition**: Workspace ID. If no workspaces are available, the default value is **0**. If a workspace is created and used, use the actual value.
    **Range**: N/A
  data.[N].flavor_type
    string    **Definition**: Resource type of the image.
    **Range**:
    - **ASCEND_SNT9**: 910 chip
    - **ASCEND_SNT9B**: 910B chip
    - **ASCEND_SNT3**: 310 chip
  data.[N].swr_instance_id
    string    **Definition**: Enterprise edition SWR repository ID.
    **Range**: N/A
  data.[N].show_name
    string    **Definition**: Image display name. This parameter is available only for preset images.
  data.[N].show_tag
    string    **Definition**: Image display version. This parameter is available only for preset images.
  data.[N].tags.[N].key
    string    **Definition**: TMS tag key.
    **Range**: N/A
  data.[N].tags.[N].value
    string    **Definition**: TMS tag value.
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current": 4,
  "data": [
    {
      "arch": "x86_64",
      "create_at": 1638841805439,
      "description": "AI inference application development, preconfigured ModelBox and AI engine LibTorch, only SSH connection supported.",
      "dev_services": [
        "AI_FLOW",
        "SSH"
      ],
      "id": "e1a07296-22a8-4f05-8bc8-e936c8e54103",
      "name": "modelbox1.3.0-libtorch1.9.1-cuda10.2-cudnn8-euler2.9.6",
      "resource_categories": [
        "GPU"
      ],
      "service_type": "TRAIN",
      "status": "ACTIVE",
      "swr_path": "swr.xxx.com/atelier/modelarts-modelbox-libtorch-gpu-x86:1.3.0-20221027202714-160a680",
      "tag": "1.3.0-20221027202714-160a680",
      "type": "BUILD_IN",
      "update_at": 1638234504492,
      "workspace_id": "0"
    },
    {
      "arch": "x86_64",
      "create_at": 1638841805439,
      "description": "CPU and GPU general algorithm development and training, preconfigured with AI engine PyTorch1.8",
      "dev_services": [
        "NOTEBOOK",
        "SSH"
      ],
      "id": "278e88d1-5b71-4766-8502-b3ba72e824d9",
      "name": "pytorch1.8-cuda10.2-cudnn7-ubuntu18.04",
      "resource_categories": [
        "GPU",
        "CPU"
      ],
      "service_type": "COMMON",
      "status": "ACTIVE",
      "swr_path": "swr.xxx.com/atelier/pytorch_1_8:pytorch_1.8.0-cuda_10.2-py_3.7-ubuntu_18.04-x86_64-20220926104358-041ba2e",
      "tag": "pytorch_1.8.0-cuda_10.2-py_3.7-ubuntu_18.04-x86_64-20220926104358-041ba2e",
      "type": "BUILD_IN",
      "update_at": 1638234504492,
      "workspace_id": "0"
    }
  ],
  "pages": 54,
  "size": 2,
  "total": 107
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
