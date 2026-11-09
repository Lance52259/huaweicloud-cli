# CreateDataImageInSafeMode

This API is used to create a data disk image from a data disk image file uploaded to the OBS bucket. The API is an asynchronous one. If it is successfully called, the cloud service system receives the request. However, you need to use the asynchronous job query API to query the image creation status. For details, see Asynchronous Job Query.

- Service: IMS (IMS)
- API Version: v2
- Request: `POST /v2.1/cloudimages/dataimages/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --image_url
    required    string    body    Specifies the URL of the external image file in the OBS bucket.
    The format is OBS bucket name:Image file name.
  --min_disk
    required    integer    body    Specifies the minimum size of the data disk.
    Value range: 40 GB to 2048 GB
  --name
    required    string    body    Specifies the image name. For detailed description, see Image Attributes.
  --cmk_id
    optional    string    body    Specifies the master key used for encrypting an image. For its value, see the Key Management Service User Guide.
  --description
    optional    string    body    Provides supplementary information about the image. For detailed description, see Image Attributes. The value contains a maximum of 1024 characters and consists of only letters and digits. Carriage returns and angle brackets (< >) are not allowed. This parameter is left blank by default.
  --enterprise_project_id
    optional    string    body    Specifies the enterprise project that the image belongs to.
    If the value is 0 or left blank, the image belongs to the default enterprise project.
    If the value is a UUID, the image belongs to the enterprise project corresponding to the UUID.
    For more information about enterprise projects and how to obtain enterprise project IDs, see Enterprise Center.
  --image_tags.[N].key
    optional    string    body    Specifies the tag key.
  --image_tags.[N].value
    optional    string    body    Specifies the tag value.
  --os_type
    optional    string    body    Specifies the OS type.
    It can only be Windows or Linux. The default is Linux.
  --tags.[N]
    optional    array<string>    body    Specifies image tags. This parameter is left blank by default.
    For detailed parameter description, see Image Tag Data Formats.
    Use either tags or image_tags.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IMS CreateDataImageInSafeMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IMS CreateDataImageInSafeMode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cmk_id": "string",
    "description": "string",
    "enterprise_project_id": "string",
    "image_tags": [
      {
        "key": "key1",
        "value": "value1"
      }
    ],
    "image_url": "string",
    "min_disk": 0,
    "name": "string",
    "os_type": "Windows",
    "tags": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IMS CreateDataImageInSafeMode --cli-profile=profileName --cli-jsonInput=request.json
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
  "job_id": "4010a32b5f909853015f90aaa24b0015"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
