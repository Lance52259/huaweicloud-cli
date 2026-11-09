# RegisterImage

This API is used to register a custom image with ModelArts image management. 
This API applies to the following scenario: When you need to integrate a custom image (such as a specific algorithm environment, tool chain, or configuration) into ModelArts, you can use this API to register the image with image management for future use. Before using this API, ensure that you have the ModelArts image management permission and valid image path and the required image format are provided. After the registration is complete, the custom image is successfully added to the ModelArts image list. You can use this image subsequently. If the image path is invalid, the image format does not meet the requirements, or you do not have the relevant permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/images`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --swr_path
    required    string    body    **Definition**: SWR image path.
    **Constraints**: N/A
    **Range**: The value can contain 16 to 2,048 characters. The address format is [repository_address[:port]]/[namespace]/[image_name]:[tag].
    **Default Value**: N/A
  --arch
    optional    string    body    **Definition**: Processor architecture supported by the image.
    **Constraints**: N/A
    **Range**:
    - **X86_64**: x86 architecture
    - **AARCH64**: Arm architecture
    
    **Default Value**: **x86_64**
  --description
    optional    string    body    **Definition**: Image description.
    **Constraints**: N/A
    **Range**: Up to 512 characters
    **Default Value**: N/A
  --flavor_type
    optional    string    body    **Definition**: Resource type.
    **Constraints**: N/A
    **Range**:
    - **ASCEND_SNT9**: 910 chip
    - **ASCEND_SNT9B**: 910B chip
    - **ASCEND_SNT3**: 310 chip
    
    **Default Value**: N/A
  --origin
    optional    string    body    **Definition**: Image source. This parameter is optional.
    **Constraints**: N/A
    **Range**:
    - **CUSTOMIZE**: custom image
    - **IMAGE_SAVE**: image saved by a notebook instance
    
    **Default Value**: **CUSTOMIZE**
  --read_me
    optional    string    body    **Definition**: Image guide.
    **Constraints**: N/A
    **Range**: The value can contain at most 3,000 characters.
    **Default Value**: N/A
  --resource_category.[N]
    optional    array<string>    body    **Definition**: Flavor supported by the image. The default value is **CPU** or **GPU**. **Range**:
    - **CPU**
    - **GPU**
    - [**ASCEND**](tag:hc,hk,fcs_super)
    
    **Constraints**: N/A
  --service_type
    optional    string    body    **Definition**: Supported image types.
    **Constraints**: N/A
    **Range**:
    - **COMMON**: common image
    - **INFERENCE**: image used for inference
    - **TRAIN**: image used for training
    - **DEV**: image used for development and debugging
    - **UNKNOWN**: image whose supported services are not specified
    
    **Default Value**: **UNKNOWN**
  --services.[N]
    optional    array<string>    body    **Definition**: Services supported by the image. The default value is **NOTEBOOK** or **SSH**. **Range**:
    - **NOTEBOOK**: You can access a notebook instance using HTTPS.
    - **SSH**: You can remotely access a notebook instance from a local IDE through SSH.
    
    **Constraints**: N/A
  --swr_instance_id
    optional    string    body    **Definition**: Enterprise edition SWR repository ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tags.[N]
    optional    array<string>    body    **Definition**: Tag of the image group to which the image belongs..
    **Constraints**: A maximum of 20 tags are supported.
    **Range**: The maximum length of a key is 128 characters, and the maximum length of a value is 255 characters.
    **Default Value**: N/A
  --visibility
    optional    string    body    **Definition**: Image visibility.
    **Constraints**: N/A
    **Range**:
    - **PRIVATE**: private image
    - **PUBLIC**: All users can perform read-only operations based on **image_id**.
    
    **Default Value**: **PRIVATE**
  --workspace_id
    optional    string    body    **Definition**: Workspace ID. [For details about how to obtain the ID, see [Querying the Workspace List](ListWorkspace.xml).] (tag:hc,hk)If no workspaces are available, the default value is **0**. If a workspace is created and used, use the actual value.
    **Constraints**: N/A
    **Range**: This value must contain 0 or 32 characters. Only digits or lowercase letters are allowed.
    **Default Value**: **0**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts RegisterImage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts RegisterImage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "arch": "AARCH64",
    "description": "string",
    "flavor_type": "string",
    "origin": "CUSTOMIZE",
    "read_me": "string",
    "resource_category": [
      {}
    ],
    "service_type": "COMMON",
    "services": [
      {}
    ],
    "swr_instance_id": "string",
    "swr_path": "string",
    "tags": [
      {}
    ],
    "visibility": "PRIVATE",
    "workspace_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts RegisterImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  arch
    string    **Definition**: Processor architecture supported by the image.
    **Range**
    - **X86_64**: x86 architecture
    - **AARCH64**: Arm architecture
  create_at
    integer    **Definition**: UTC time when the image is created, accurate to millisecond.
    **Range**: N/A
  description
    string    **Definition**: Image description.
    **Range**: Up to 512 characters
  dev_services.[N]
    array<string>    **Definition**: Services supported by the image.
    **Range**:
    - **NOTEBOOK**: You can access a notebook instance using HTTPS.
    - **SSH**: You can remotely access a notebook instance from a local IDE through SSH.
  id
    string    **Definition**: ID of the image used for creating notebook instances. The ID is in Universally Unique Identifier (UUID) format. For details, see [Querying Supported Images](ListImage.xml).
    **Range**: N/A
  name
    string    **Definition**: Image name.
    **Range**: The name can contain a maximum of 512 characters. Lowercase letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
  namespace
    string    **Definition**: Organization to which the image belongs. You can create and view an organization on the **Organization Management** page of the SWR console.
    **Range**: N/A
  origin
    string    **Definition**: Image source.
    **Range**:
    - **CUSTOMIZE**: custom image
    - **IMAGE_SAVE**: image saved by a notebook instance
  resource_categories.[N]
    array<string>    **Definition**: Flavors supported by the image. **Range**:
    - **CPU**
    - **GPU**
    - [**ASCEND**](tag:hc,hk,fcs_super)
  service_type
    string    **Definition**: Supported image types.
    **Range**:
    - **COMMON**: common image
    - **INFERENCE**: image used for inference
    - **TRAIN**: image used for training
    - **DEV**: image used for development and debugging
    - **UNKNOWN**: image whose supported services are not specified
  size
    integer    **Definition**: Image size, in KB.
    **Range**: N/A
  status
    string    **Definition**: Image status.
    **Range**:
    - **INIT**: The image is being initialized.
    - **CREATING**: The image is being saved. In this case, the notebook instance is unavailable.
    - **CREATE_FAILED**: Saving the image failed.
    - **ERROR**: An error occurs.
    - **DELETED**: The image has been deleted.
    - **ACTIVE**: The image has been saved, which you can view on the SWR console and use to create notebook instances.
  status_message
    string    **Definition**: Build information during image saving.
    **Range**: N/A
  support_res_categories.[N]
    array<string>    **Definition**: Flavors supported by the image. **Range**:
    - **CPU**
    - **GPU**
    - [**ASCEND**](tag:hc,hk,fcs_super)
  swr_path
    string    **Definition**: SWR image path.
    **Range**: N/A
  tag
    string    **Definition**: Image tag.
    **Range**: N/A
  type
    string    **Definition**: Image type.
    **Range**:
    - **BUILD_IN**: built-in system image
    - **DEDICATED**: image you have saved
  update_at
    integer    **Definition**: Time (UTC) when the image was last updated, accurate to millisecond.
    **Range**: N/A
  visibility
    string    **Definition**: Image visibility.
    **Range**:
    - **PRIVATE**: private image
    - **PUBLIC**: All users can perform read-only operations based on **image_id**.
  workspace_id
    string    **Definition**: Workspace ID. If no workspaces are available, the default value is **0**. If a workspace is created and used, use the actual value.
    **Range**: N/A
  flavor_type
    string    **Definition**: Resource type of the image.
    **Range**:
    - **ASCEND_SNT9**: 910 chip
    - **ASCEND_SNT9B**: 910B chip
    - **ASCEND_SNT3**: 310 chip
  swr_instance_id
    string    **Definition**: Enterprise edition SWR repository ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  show_name
    string    **Definition**: Image display name. This parameter is available only for preset images.
  show_tag
    string    **Definition**: Image display version. This parameter is available only for preset images.
  tags.[N].key
    string    **Definition**: TMS tag key.
    **Range**: N/A
  tags.[N].value
    string    **Definition**: TMS tag value.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "arch": "x86_64",
  "create_at": 1671708630448,
  "description": "",
  "dev_services": [
    "NOTEBOOK",
    "SSH"
  ],
  "id": "708ca95d-c601-4dc7-86b9-670adfd5e818",
  "name": "pytorch_1_8",
  "namespace": "op_svc_modelarts_container2",
  "origin": "CUSTOMIZE",
  "resource_categories": [
    "CPU"
  ],
  "service_type": "UNKNOWN",
  "size": 3376133259,
  "status": "ACTIVE",
  "swr_path": "swr.xxx.com/op_svc_modelarts_container2/pytorch_1_8:train-pytorch_1.8.0-cuda_10.2-py_3.7",
  "tag": "train-pytorch_1.8.0-cuda_10.2-py_3.7",
  "type": "DEDICATED",
  "update_at": 1671708630448,
  "visibility": "PRIVATE",
  "workspace_id": "0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
