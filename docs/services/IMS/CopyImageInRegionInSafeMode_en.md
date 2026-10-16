# CopyImageInRegionInSafeMode

This API is an extension one and is used to copy an existing image to another image. When replicating an image, you can change the image attributes to meet the requirements of different scenarios.
This API is an asynchronous one. If job_id is returned, the task is successfully delivered. You need to query the status of the asynchronous task. If the status is success, the task is successfully executed. If the status is failed, the task fails. For details about how to query the status of an asynchronous task, see Asynchronous Job Query.

- Service: IMS (IMS)
- API Version: v2
- Request: `POST /v2.1/cloudimages/{{image_id}}/copy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --image_id
    required    string    path    Specifies the image ID.
  --name
    required    string    body    Specifies the image name.
  --cmk_id
    optional    string    body    Specifies the encryption key. This parameter is left blank by default.
  --description
    optional    string    body    Provides supplementary information about the image. For detailed description, see Image Attributes. The value contains a maximum of 1024 characters and consists of only letters and digits. Carriage returns and angle brackets (< >) are not allowed. This parameter is left blank by default.
  --enterprise_project_id
    optional    string    body    Indicates the enterprise project that the image belongs to.
    If the value is 0 or left blank, the image belongs to the default enterprise project.
    If the value is a UUID, the image belongs to the enterprise project corresponding to the UUID.
    For more information about enterprise projects and how to obtain enterprise project IDs, see Enterprise Center.
```

## Examples

1. Run `hcloud IMS CopyImageInRegionInSafeMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IMS CopyImageInRegionInSafeMode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cmk_id": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "name": "value"
  },
  "path": {
    "image_id": "value"
  }
}
```

```bash
hcloud IMS CopyImageInRegionInSafeMode --cli-profile=profileName --cli-jsonInput=request.json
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
  "job_id": "edc89b490d7d4392898e19b2deb34797"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
