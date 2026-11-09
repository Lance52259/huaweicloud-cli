# CreateImage

This API is used to save a running instance as a container image. 
This API applies to the following scenario: When you need to save the current running environment for future use or development, you can use this API to save an instance as an image. Before using this API, ensure that you have logged in to the system and have the permission to access the target instance. In addition, the instance must be running. After this API is called, the system saves the running instance as a container image, including the installed dependency packages and plug-ins. If you do not have the permission to access the specified instance or the instance is not running, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/notebooks/{{id}}/create-image`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: Notebook instance ID. The ID is in the format of a Universally Unique Identifier (UUID). For details about how to obtain the ID, see [[Querying Notebook Instances](https://support.huaweicloud.com/intl/en-us/api-modelarts/ListNotebooks.html#section0)](tag:hk).
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --name
    required    string    body    **Definition**: Image name.
    **Constraints**: N/A
    **Range**: The value can contain up to 128 characters. Only lowercase letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. The string must start and end with a lowercase letter or digit.
    **Default Value**: N/A
  --namespace
    required    string    body    **Definition**: Organization to which the image belongs. You can create and view an organization on the **Organization Management** page of the SWR console.
    **Constraints**: N/A
    **Range**: The value can contain a maximum of 64 characters and must start with a lowercase letter. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
    **Default Value**: N/A
  --description
    optional    string    body    **Definition**: Image description.
    **Constraints**: N/A
    **Range**: Up to 512 characters
    **Default Value**: N/A
  --swr_instance_domain
    optional    string    body    **Definition**: Enterprise edition SWR repository domain name.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --swr_instance_id
    optional    string    body    **Definition**: Enterprise edition SWR repository ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tag
    optional    string    body    **Definition**: Image tag.
    **Constraints**: N/A
    **Range**: The value can contain a maximum of 64 characters. Letters, digits, hyphens (-), underscores (_), and commas (,) are allowed.
    **Default Value**: N/A
  --workspace_id
    optional    string    body    **Definition**: Workspace ID. [For details about how to obtain the ID, see [Querying the Workspace List](ListWorkspace.xml).] (tag:hc,hk)If no workspaces are available, the default value is **0**. If a workspace is created and used, use the actual value.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: **0**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreateImage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateImage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "name": "string",
    "namespace": "string",
    "swr_instance_domain": "string",
    "swr_instance_id": "string",
    "tag": "string",
    "workspace_id": "string"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreateImage --cli-profile=profileName --cli-jsonInput=request.json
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
  "create_at": 1671786468811,
  "description": "notebook2.0 20200816",
  "dev_services": [
    "SSH",
    "NOTEBOOK"
  ],
  "id": "4e0d1854-63e5-4517-b683-a0ee97a692a1",
  "name": "pytorch1_4",
  "namespace": "atelier-auto",
  "origin": "IMAGE_SAVE",
  "resource_categories": [
    "CPU",
    "GPU"
  ],
  "service_type": "TRAIN",
  "status": "INIT",
  "swr_path": "swr.xxxxx.com/atelier-auto/pytorch1_4:20221223",
  "tag": "20221223",
  "type": "DEDICATED",
  "update_at": 1671786468811,
  "visibility": "PRIVATE",
  "workspace_id": "0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
