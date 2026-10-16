# BatchUpdateMembers

This API is an extension one and used to update the image sharing status after the tenant accepts or rejects the shared images.
This API is an asynchronous one. If job_id is returned, the task is successfully delivered. You need to query the status of the asynchronous task. If the status is success, the task is successfully executed. If the status is failed, the task fails. For details about how to query the status of an asynchronous task, see Asynchronous Job Query.

- Service: IMS (IMS)
- API Version: v2
- Request: `PUT /v1/cloudimages/members`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --images.[N]
    required    array<string>    body    Specifies the image IDs.
  --project_id
    required    string    body    Specifies the project ID.
  --status
    required    string    body    Specifies whether a shared image will be accepted or declined.
    The value can be one of the following:
    accepted: indicates that a shared image is accepted. After an image is accepted, the image is displayed in the image list. You can use the image to create ECSs.
    rejected: indicates that a shared image is declined. After an image is declined, the image is not displayed in the image list. However, you can still use the image to create ECSs.
  --vault_id
    optional    string    body    Specifies the ID of a vault.
    This parameter is mandatory if you want to accept a shared full-ECS image created from a CBR backup.
```

## Examples

1. Run `hcloud IMS BatchUpdateMembers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IMS BatchUpdateMembers --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "images": [
      {}
    ],
    "project_id": "value",
    "status": "value",
    "vault_id": "value"
  }
}
```

```bash
hcloud IMS BatchUpdateMembers --cli-profile=profileName --cli-jsonInput=request.json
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
