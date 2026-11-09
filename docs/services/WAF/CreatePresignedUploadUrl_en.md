# CreatePresignedUploadUrl

Batch get OBS PUT pre-signed upload URLs (frontend uploads images directly to OBS, backend does not forward binary data; validates item by item, supports partial success, returns results in order)

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/aiguard/atlases/{{atlas_id}}/images/presigned-upload-url`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --atlas_id
    required    string    path    Image library ID
  --images.[N].image_name
    required    string    body    Image name (suffix must be jpg/jpeg/png/bmp)
  --images.[N].image_size
    required    integer    body    Image size in bytes (not exceeding max_image_size, default 5MB)
  --images.[N].upload_content_type
    required    string    body    Upload content type (included as Content-Type header in OBS pre-signature; client must use the same value when uploading via PUT)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF CreatePresignedUploadUrl --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF CreatePresignedUploadUrl --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "images": [
      {
        "image_name": "string",
        "image_size": 0,
        "upload_content_type": "string"
      }
    ]
  },
  "path": {
    "atlas_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF CreatePresignedUploadUrl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].image_name
    string    Image name (corresponds to request item, returned in order)
  results.[N].image_id
    string    Backend-generated image ID (used to add the image to the library after frontend PUT upload); empty on failure
  results.[N].upload_url
    string    OBS PUT pre-signed upload URL; empty on failure
  results.[N].expire
    integer    Pre-signed URL expiration time in seconds; empty on failure
  results.[N].success
    boolean    Whether the operation was successful
  results.[N].error_msg
    string    Failure reason (e.g., unsupported format, size exceeded)
  results.[N].error_code
    string    Failure error code (paired with error_msg for client-side error handling)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "error_code": "string",
      "error_msg": "string",
      "expire": 0,
      "image_id": "string",
      "image_name": "string",
      "success": true,
      "upload_url": "string"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
