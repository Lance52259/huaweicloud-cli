# ExportImageInSafeMode

This is an extension API and used to export a private image to an OBS bucket.

- Service: IMS (IMS)
- API Version: v2
- Request: `POST /v2.1/cloudimages/{{image_id}}/file`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud IMS ExportImageInSafeMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IMS ExportImageInSafeMode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bucket_url": "value",
    "file_format": "value",
    "is_quick_export": true
  },
  "path": {
    "image_id": "value"
  }
}
```

```bash
hcloud IMS ExportImageInSafeMode --cli-profile=profileName --cli-jsonInput=request.json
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
  "job_id": "4010a32b5f909853015f90aaa24b0015"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
