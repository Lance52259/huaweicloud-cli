# ImportImageQuickInSafeMode

This API is used to quickly create a private image from an oversized external image file that has uploaded to the OBS bucket. Currently, only ZVHD2 and RAW image files are supported, and the size of an image file cannot exceed 1 TB.
The fast image creation function is only available for image files in RAW or ZVHD2 format. For other formats of image files that are smaller than 128 GB, you are advised to import these files with the common method.
The API is an asynchronous one. If it is successfully called, the cloud service system receives the request. However, you need to use the asynchronous job query API to query the image creation status. For details, see Asynchronous Job Query.

- Service: IMS (IMS)
- API Version: v2
- Request: `POST /v2.1/cloudimages/quickimport/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --image_url
    required    string    body    Specifies the URL of the external image file in the OBS bucket.
    This parameter is mandatory if an external image file in the OBS bucket is used to create an image. The format is OBS bucket name:Image file name.
  --min_disk
    required    integer    body    Specifies the minimum size (GB) of the system disk.
    This parameter is mandatory if an external image file in the OBS bucket is used to create an image.
    The value ranges from 1 to 1024 and must be greater than the size of the selected image file.
  --name
    required    string    body    Specifies the image name.
  --os_version
    required    string    body    Specifies the OS version.
    This parameter is valid if an external image file uploaded to the OBS bucket is used to create an image.
  --architecture
    optional    string    body    Specifies the image architecture type. Available values include:
    x86
    arm
    The default value is x86.
  --description
    optional    string    body    Provides supplementary information about the image.
    For detailed description, see Image Attributes.
    The value contains a maximum of 1024 characters and consists of only letters and digits. Carriage returns and angle brackets (< >) are not allowed. This parameter is left blank by default.
  --enterprise_project_id
    optional    string    body    Specifies the enterprise project to which the image belongs.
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
  --license_type
    optional    string    body    Indicates the type of the license used by the operating system. The options are as follows:
    platform: HUAWEI CLOUD official license
    Byol: Bring Your Own License, Currently, only the Windows operating system supports this parameter.
  --os_type
    optional    string    body    Specifies the OS version.
    When a data disk image created, the value can be Linux or Windows. The default is Linux.
  --tags.[N]
    optional    array<string>    body    Lists the image tags. This parameter is left blank by default.
    Set either tags or image_tags.
  --type
    optional    string    body    Specifies the image type. The parameter value is ECS/BMS for system disk images. The default value is ECS.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IMS ImportImageQuickInSafeMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IMS ImportImageQuickInSafeMode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "architecture": "x86",
    "description": "string",
    "enterprise_project_id": "string",
    "hw_firmware_type": "bios",
    "image_tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "image_url": "string",
    "license_type": "string",
    "min_disk": 0,
    "name": "string",
    "os_type": "Linux",
    "os_version": "string",
    "tags": [
      {}
    ],
    "type": "ECS"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IMS ImportImageQuickInSafeMode --cli-profile=profileName --cli-jsonInput=request.json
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
