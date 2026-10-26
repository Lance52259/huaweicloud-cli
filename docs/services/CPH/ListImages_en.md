# ListImages

This API is used to query custom images.

- Service: CPH (CPH)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cloud-phone/images`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --create_since
    optional    integer    query    Specifies the start time.
  --create_until
    optional    integer    query    Specifies the end time.
  --image_id
    optional    string    query    Specifies the image ID.
  --image_name
    optional    string    query    Specifies the image name.
  --image_type
    optional    string    query    Specifies the image type.
    - **private**: private images
    - **share**: shared images
  --limit
    optional    integer    query    Specifies the number of resources returned on each page. The value ranges from **1** to **100** (default). Generally, this parameter is set to **10**, **20**, or **50**.
  --offset
    optional    integer    query    If the offset is **0** (default value) or an integer greater than 0, all resources after the offset will be queried.
  --src_project_id
    optional    string    query    Specifies the project ID of the account that provides the image to share.
  --status
    optional    integer    query    Specifies the image status.
    - **0**: The image is being created.
    - **1**: The image can be used.
    - **2**: The image failed to be created.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPH ListImages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH ListImages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_since": 1,
    "create_until": 1,
    "image_id": "value",
    "image_name": "value",
    "image_type": "value",
    "limit": 1,
    "offset": 1,
    "src_project_id": "value",
    "status": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPH ListImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  image_infos.[N].domain_id
    string    Specifies the ID of the tenant to which the image belongs.
  image_infos.[N].image_name
    string    Specifies the image name.
  image_infos.[N].update_time
    string    Specifies when the image was updated.
  image_infos.[N].create_time
    string    Specifies the time when the image was created.
  image_infos.[N].image_size
    integer    Specifies the image size, in bytes.
  image_infos.[N].project_id
    string    Specifies the project ID. (This parameter is returned only when **image_type** is set to **private**.)
  image_infos.[N].image_id
    string    Specifies the image ID.
  image_infos.[N].image_version
    string    Specifies the AOSP version of the image.
  image_infos.[N].image_type
    string    Specifies the image type. The value can be **private** (private images) and **share** (shared images).
  image_infos.[N].status
    integer    Specifies the image status.
    - **0**: The image is being created.
    - **1**: The image can be used.
    - **2**: The image failed to be created.
  image_infos.[N].src_project_id
    string    Specifies the project ID of the account that provides the image to share. (This parameter is returned only when **image_type** is set to **share**.)
  total
    integer    Specifies the total number of records returned.
  request_id
    string    Specifies the unique request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "image_infos": [
    {
      "create_time": "2024-04-11T06:38:21Z",
      "domain_id": "4a2a9967e4514c388a4c945efcbab9d6",
      "image_id": "23030320230421e300221a2000004433",
      "image_name": "cph-private-image",
      "image_size": 1306150912,
      "image_type": "private",
      "image_version": "AOSP 9.0",
      "project_id": "3a63a229aa6e47bab2153b44a7f3f50d",
      "status": 1,
      "update_time": "2024-04-11T06:38:21Z"
    }
  ],
  "request_id": "bff458ad55f24751b0b226119ab4f9fd",
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
