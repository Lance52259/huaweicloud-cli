# GlanceCreateImageMetadata

This API is used to create image metadata. After the API is successfully invoked, the image metadata is created, but the image file does not exist yet.

- Service: IMS (IMS)
- API Version: v2
- Request: `POST /v2/images`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --__os_version
    optional    string    body    Specifies the image OS version. If this parameter is not specified, the value Other Linux(64 bit) will be used. In that case, the ECS creation using this image may fail, and the ECS created using this image may fail to run properly.
  --container_format
    optional    string    body    Specifies the container format. The default value is bare.
  --disk_format
    optional    string    body    Specifies the image file format. The value can be vhd, zvhd, raw, zvhd2, or qcow2. The default value is vhd.
  --min_disk
    optional    integer    body    Specifies the minimum disk space (GB) required for running the image. The value ranges from 40 GB to 255 GB. The value of this parameter must be greater than the image system disk capacity. Otherwise, the ECS creation may fail.
  --min_ram
    optional    integer    body    Specifies the minimum memory size (MB) required for running the image. The parameter value depends on ECS specifications. The default value is 0.
  --name
    optional    string    body    Specifies the image name. If this parameter is not specified, its value is empty by default. In that case, ECS creation using this image will fail. The name contains 1 to 255 characters. For detailed description, see Image Attributes. This parameter is left blank by default.
  --protected
    optional    boolean    body    Specifies whether the image is protected. A protected image cannot be deleted. The default value is false.
  --tags.[N]
    optional    array<string>    body    Lists the image tags. The tag contains 1 to 255 characters. The value is left blank by default.
  --visibility
    optional    string    body    Specifies whether the image is available to other tenants. The default value is private. When creating image metadata, the value of visibility can be set to private only.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IMS GlanceCreateImageMetadata --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IMS GlanceCreateImageMetadata --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "__os_version": "Ubuntu 14.04 server 64bit",
    "container_format": "bare",
    "disk_format": "vhd",
    "min_disk": 1,
    "min_ram": 1024,
    "name": "test",
    "protected": false,
    "tags": [
      {}
    ],
    "visibility": "private"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IMS GlanceCreateImageMetadata --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  visibility
    string    Specifies whether the image is available to other tenants. The default value is private. When creating image metadata, the value of visibility can be set to private only.
  name
    string    Specifies the image name. If this parameter is not specified, its value is empty by default. In that case, ECS creation using this image will fail. The name contains 1 to 255 characters. For detailed description, see Image Attributes. This parameter is left blank by default.
  protected
    boolean    Specifies whether the image is protected. A protected image cannot be deleted. The default value is false.
  container_format
    string    Specifies the container format. The default value is bare.
  disk_format
    string    Specifies the image file format. The value can be vhd, zvhd, raw, zvhd2, or qcow2. The default value is vhd.
  tags.[N]
    array<string>    Lists the image tags. The tag contains 1 to 255 characters. The value is left blank by default.
  min_ram
    integer    Specifies the minimum memory size (MB) required for running the image. The parameter value depends on ECS specifications. The default value is 0.
  min_disk
    integer    Specifies the minimum disk space (GB) required for running the image. The value ranges from 40 GB to 255 GB. The value of this parameter must be greater than the image system disk capacity. Otherwise, the ECS creation may fail.
  status
    string    Specifies the image status. The value can be one of the following:
    queued: indicates that the image metadata has already been created, and it is ready for the image file to upload.
    saving: indicates that the image file is being uploaded to the backend storage.
    deleted: indicates that the image has been deleted.
    killed: indicates that an error occurs on the image uploading.
    active: indicates that the image is available for use.
  created_at
    string    Specifies the time when the image was created. The value is in UTC format.
  updated_at
    string    Specifies the time when the image was updated. The value is in UTC format.
  self
    string    Specifies the image URL.
  id
    string    Specifies the image ID. After the image creation API is called, the image ID must be saved. The image ID is used to invoke the image uploading API and upload the image.
  file
    string    Specifies the URL for uploading and downloading the image file.
  schema
    string    Specifies the URL for accessing the schema.
  __image_source_type
    string    Specifies the image backend storage type. Only UDS is supported currently.
  __image_size
    string    Specifies the image size. The unit is byte.
  __isregistered
    string    Specifies whether the image is registered. Only registered images can be queried on the portal. The value is true.
  __os_version
    string    Specifies the image OS version.
  __os_type
    string    Specifies the image OS type. The value of this parameter depends on that of __os_version. The value can be Windows, Linux, or other.
  __platform
    string    Specifies the OS platform supported by the image. The value of this parameter depends on that of __os_version.
  __os_bit
    string    Specifies the OS bit. The value of this parameter depends on that of __os_version. The value can be 32 or 64.
  __imagetype
    string    Specifies the image type. private indicates a private image.
  virtual_env_type
    string    Specifies the platform type.
    Specifies the environment where the image is used. The value can be FusionCompute, Ironic, DataImage, or IsoImage.
    For an ECS image, the value is FusionCompute.
    For a data disk image, the value is DataImage.
    For a BMS image, the value is Ironic.
    For an ISO image, the value is IsoImage.
  owner
    string    Specifies the ID of the project to which the image belongs.
  virtual_size
    integer    Specifies the virtual size of the image. The unit is byte.
  properties
    object    Specifies a collection of image attributes instead of a specified attribute.
  __root_origin
    string    Specifies that the image is created from an external image file. Value: file
  checksum
    string    Specifies the MD5 value of the image file.
  size
    integer    This parameter is unavailable currently.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "__image_size": "0",
  "__image_source_type": "uds",
  "__imagetype": "private",
  "__isregistered": "true",
  "__os_bit": "64",
  "__os_type": "Linux",
  "__os_version": "Ubuntu 14.04 server 64bit",
  "__platform": "Ubuntu",
  "container_format": "bare",
  "created_at": "2016-06-02T07:49:48Z",
  "disk_format": "vhd",
  "file": "/v2/images/4ca46bf1-5c61-48ff-b4f3-0ad4e5e3ba86/file",
  "id": "4ca46bf1-5c61-48ff-b4f3-0ad4e5e3ba86",
  "min_disk": 1,
  "min_ram": 1024,
  "name": "test",
  "owner": "b912fb4a4c464b568ecfca1071b21b10",
  "protected": false,
  "schema": "/v2/schemas/image",
  "self": "/v2/images/4ca46bf1-5c61-48ff-b4f3-0ad4e5e3ba86",
  "status": "queued",
  "tags": [
    "test",
    "image"
  ],
  "updated_at": "2016-06-02T07:49:49Z",
  "virtual_env_type": "FusionCompute",
  "visibility": "private"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
