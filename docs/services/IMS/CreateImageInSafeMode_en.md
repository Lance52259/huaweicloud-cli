# CreateImageInSafeMode

This API is used to create a private image. The following methods are supported:
Create a system or data disk image from an ECS.
Create a system disk image from an external image file uploaded to an OBS bucket.
Create a system disk image from a data disk.
The API is an asynchronous one. If it is successfully called, the cloud service system receives the request. However, you need to use the asynchronous job query API to query the image creation status. For details, see Asynchronous Job Query.

- Service: IMS (IMS)
- API Version: v2
- Request: `POST /v2.1/cloudimages/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --architecture
    optional    string    body    Specifies the image architecture type. The value can be:
    x86
    arm
  --cmk_id
    optional    string    body    Specifies the master key used for encrypting an image. For its value, see the Key Management Service User Guide.
  --data_images.[N].description
    optional    string    body    Specifies the data disk description.
  --data_images.[N].name
    optional    string    body    Specifies the name of a data disk image.
  --data_images.[N].tags.[N]
    optional    array<string>    body    Specifies the data disk image tag.
  --data_images.[N].volume_id
    optional    string    body    Specifies the data disk ID.
  --description
    optional    string    body    Specifies the image description. For detailed description, see Image Attributes. The value contains a maximum of 1024 characters and consists of only letters and digits. Carriage returns and angle brackets (< >) are not allowed. This parameter is left blank by default.
  --enterprise_project_id
    optional    string    body    Specifies the enterprise project that the image belongs to.
    If the value is 0 or left blank, the image belongs to the default enterprise project.
    If the value is a UUID, the image belongs to the enterprise project corresponding to the UUID.
    For more information about enterprise projects and how to obtain enterprise project IDs, see Enterprise Center.
  --hw_firmware_type
    optional    string    body    Specifies the ECS boot mode. The following values are supported:
    bios indicates the BIOS boot mode. This value will be used by fault if this parameter does not exist in the response.
    uefi indicates the UEFI boot mode.
  --image_tags.[N].key
    optional    string    body    Specifies the tag key.
  --image_tags.[N].value
    optional    string    body    Specifies the tag value.
  --image_url
    optional    string    body    Specifies the URL of the external image file in the OBS bucket.
    This parameter is mandatory if an external image file in the OBS bucket is used to create an image. The format is OBS bucket name:Image file name.
    To obtain an OBS bucket name:
    1.Log in to the management console and choose Storage > Object Storage Service.
    All OBS buckets are displayed in the list.
    2.Filter the OBS buckets by region and locate the target bucket in the current region.
    To obtain an OBS image file name:
    1.Log in to the management console and choose Storage > Object Storage Service.
    All OBS buckets are displayed in the list.
    2.Filter the OBS buckets by region and locate the target bucket in the current region.
    3.Click the name of the target bucket to go to the bucket details page.
    4.In the navigation pane on the left, choose Objects to display objects in the OBS bucket and then locate the external image file used to create an image.
  --instance_id
    optional    string    body    Specifies the ID of the ECS used to create the image.
    To obtain the ECS ID, perform the following operations:
    Log in to management console.
    Under Computing, click Elastic Cloud Server.
    In the ECS list, click the name of the ECS and view its ID.
  --is_config
    optional    boolean    body    Specifies whether automatic configuration is enabled.
    The value can be true or false.
    If automatic configuration is required, set the value to true. Otherwise, set the value to false The default value is false.
    For details about automatic configuration, see Registering an External Image File as a Private Image (Linux).
  --is_quick_import
    optional    boolean    body    Specifies whether an image file is imported quickly to create a data disk image.
    If yes, set the value to true.
    If no, set the value to false.
    For details about the restrictions on quick import of image files, see Importing an Image File Quickly.
  --max_ram
    optional    integer    body    Specifies the maximum memory of the image in the unit of MB.
  --min_disk
    optional    integer    body    Specifies the minimum size of the system disk in the unit of GB.
    This parameter is mandatory if an external image file in the OBS bucket is used to create an image. The value ranges from 40 GB to 255 GB.
  --min_ram
    optional    integer    body    Specifies the minimum memory required by the image in the unit of MB. The default value is 0, indicating that the memory is not restricted.
  --name
    optional    string    body    Specifies the image name.
  --os_version
    optional    string    body    Specifies the OS version.
    This parameter is valid if an external image file uploaded to the OBS bucket is used to create an image. For its value, see Values of Related Parameters.
    This parameter is mandatory when the value of is_quick_import is true, that is, a system disk image is imported using the quick import method.
  --tags.[N]
    optional    array<string>    body    Specifies tags of the image. The value is left blank by default.
    Use either tags or image_tags.
  --type
    optional    string    body    Specifies the image type.
    The value can be ECS, BMS, FusionCompute, or Ironic.
    ECS and FusionCompute: indicates an ECS image.
    BMS and Ironic: indicates a BMS image.
    The default value is ECS.
  --volume_id
    optional    string    body    Specifies the data disk ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IMS CreateImageInSafeMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IMS CreateImageInSafeMode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "architecture": "x86",
    "cmk_id": "string",
    "data_images": [
      {
        "description": "string",
        "name": "string",
        "tags": [
          {}
        ],
        "volume_id": "string"
      }
    ],
    "description": "Create a system disk image from an ECS",
    "enterprise_project_id": "string",
    "hw_firmware_type": "bios",
    "image_tags": [
      {
        "key": "key1",
        "value": "value"
      }
    ],
    "image_url": "string",
    "instance_id": "877a2cda-ba63-4e1e-b95f-e67e48b6129a",
    "is_config": true,
    "is_quick_import": true,
    "max_ram": 0,
    "min_disk": 0,
    "min_ram": 0,
    "name": "ims_test",
    "os_version": "string",
    "tags": [
      {}
    ],
    "type": "ECS",
    "volume_id": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IMS CreateImageInSafeMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Specifies the asynchronous job ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "8a12fc664fb4daa3014fb4e581380005"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
