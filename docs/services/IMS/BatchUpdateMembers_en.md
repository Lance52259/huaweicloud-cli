# BatchUpdateMembers

This API is an extension one and used to update the image sharing status after the tenant accepts or rejects the shared images.
This API is an asynchronous one. If job_id is returned, the task is successfully delivered. You need to query the status of the asynchronous task. If the status is success, the task is successfully executed. If the status is failed, the task fails. For details about how to query the status of an asynchronous task, see Asynchronous Job Query.

- Service: IMS (IMS)
- API Version: v2
- Request: `PUT /v1/cloudimages/members`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IMS BatchUpdateMembers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IMS BatchUpdateMembers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "images": [
      {}
    ],
    "project_id": "edc89b490d7d4392898e19b2deb34797",
    "status": "accepted",
    "vault_id": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IMS BatchUpdateMembers --cli-profile=profileName --cli-jsonInput=request.json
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
  "job_id": "edc89b490d7d4392898e19b2deb34797"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
