# DeleteImage

This API is used to delete an image object. For a private image, you can also delete its SWR image content using parameters. 
This API applies to the following scenarios: When an image is no longer required, the configuration is incorrect, or resources need to be cleared, you can use this API to delete the specified image object. Before using this API, ensure that the image exists and you have the permission to delete it. After the deletion is complete, the image object is permanently removed, and related resources and configurations are cleared. If the image does not exist, you do not have the operation permission, or the image is being used, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/images/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: Image ID. The ID is in the format of a Universally Unique Identifier (UUID).
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --is_force
    optional    boolean    body    **Definition**: Image content to be deleted from SWR. This parameter is valid only for private images.
    **Constraints**: N/A
    **Range**: The value can be:
    - **true**: The image content is deleted.
    - **false**: The image content is not deleted.
    
    **Default Value**: **false**
```

## Examples

```bash
hcloud ModelArts DeleteImage --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  "create_at": 1671093486722,
  "description": "",
  "dev_services": [
    "NOTEBOOK",
    "SSH"
  ],
  "id": "c9ab2b2f-edda-4556-bdbb-494e868d043c",
  "name": "mock-service-python",
  "namespace": "mock-service1",
  "origin": "CUSTOMIZE",
  "resource_categories": [
    "CPU"
  ],
  "service_type": "UNKNOWN",
  "size": 387840321,
  "status": "DELETED",
  "swr_path": "swr.xxx.com/mock-service1/mock-service-python:0.0.17",
  "tag": "0.0.17",
  "type": "DEDICATED",
  "update_at": 1671093486722,
  "visibility": "PRIVATE",
  "workspace_id": "0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
