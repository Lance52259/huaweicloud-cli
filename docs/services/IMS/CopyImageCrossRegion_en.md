# CopyImageCrossRegion

This API is an extension one and is used to replicate a private from one region to another region to create ECSs of the same type. This allows you to migrate services between regions.
This API is an asynchronous one. If job_id is returned, the task is successfully delivered. You need to query the status of the asynchronous task. If the status is success, the task is successfully executed. If the status is failed, the task fails.

- Service: IMS (IMS)
- API Version: v2
- Request: `POST /v1/cloudimages/{{image_id}}/cross_region_copy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --image_id
    required    string    path    Specifies the image ID.
  --agency_name
    required    string    body    Specifies the agency name.
  --name
    required    string    body    Specifies the image name.
  --project_name
    required    string    body    Specifies the name of the project in the destination region.
  --region
    required    string    body    Specifies the ID of the destination region.
  --description
    optional    string    body    Provides supplementary information about the image. For detailed description, see Image Attributes. The value contains a maximum of 1024 characters and consists of only letters and digits. Carriage returns and angle brackets (< >) are not allowed. This parameter is left blank by default.
  --vault_id
    optional    string    body    You can obtain the vault ID from the CBR console or by referring to Querying the Vault List.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IMS CopyImageCrossRegion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IMS CopyImageCrossRegion --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_name": "ims_copy_image",
    "description": "test copy",
    "name": "ims_encrypted_copy3",
    "project_name": "cn-shenzhen-1",
    "region": "cn-shenzhen-1",
    "vault_id": "6yhtb5df-1bc3-4c3f-893e-3e4716yhgt61"
  },
  "path": {
    "image_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IMS CopyImageCrossRegion --cli-profile=profileName --cli-jsonInput=request.json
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
