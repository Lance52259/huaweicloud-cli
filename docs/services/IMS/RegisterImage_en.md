# RegisterImage

This API is used to register an image file as an uninitialized private image on the cloud platform.
The following describes how to use this API:
Upload the image file to an OBS bucket. For details, see Uploading a File or Folder.
Use the image metadata creation API to create image metadata. After the API is invoked successfully, save the image ID. For how to create image metadata, see Creating Image Metadata (Native OpenStack API).
Use the API for registering images and the image ID obtained in 2 to register the image file as a private image.
After the API is successfully invoked as an asynchronous one, the cloud service system receives a request. Query the image status using the image ID and check whether the image file is successfully registered. When the image status changes to active, the image file is successfully registered as a private image.
For details about how to query the status of an asynchronous task, see Asynchronous Job Query.

- Service: IMS (IMS)
- API Version: v2
- Request: `PUT /v1/cloudimages/{{image_id}}/upload`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --image_id
    required    string    path    Specifies the image ID.
    image_id is the ID of the image you created by invoking the API for creating image metadata. Registration may fail if you use other image IDs.
    After this API is invoked, you can check the image status with the image ID. When the image status changes to active, the image file is successfully registered. For details, see Querying Image Details (Native OpenStack API).
  --image_url
    required    string    body    Specifies the URL of the image file in the format of Bucket name:File name.
    Image files in the bucket can be in ZVHD, QCOW2, VHD, RAW, VHDX, QED, VDI, QCOW, ZVHD2, ISO, or VMDK format.
```

## Examples

```bash
hcloud IMS RegisterImage --cli-profile=profileName --image_id=value --image_url=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  "job_id": " b912fb4a4c464b568ecfca1071b21b10"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
