# ExportImageInSafeMode

This is an extension API and used to export a private image to an OBS bucket.

- Service: IMS (IMS)
- API Version: v2
- Request: `POST /v2.1/cloudimages/{{image_id}}/file`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --image_id
    required    string    path    Specifies the image ID.
  --bucket_url
    required    string    body    Specifies the URL of the image file in the format of Bucket name:File name.
    NOTE: The storage class of the OBS bucket must be Standard.
  --file_format
    required    string    body    Specifies the file format. The value can be qcow2, vhd, zvhd, or vmdk.
  --is_quick_export
    optional    boolean    body    Whether to enable fast export. The value can be true or false.
    NOTE: If fast export is enabled, file_format cannot be specified.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IMS ExportImageInSafeMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IMS ExportImageInSafeMode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bucket_url": "string",
    "file_format": "qcow2",
    "is_quick_export": true
  },
  "path": {
    "image_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IMS ExportImageInSafeMode --cli-profile=profileName --cli-jsonInput=request.json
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
