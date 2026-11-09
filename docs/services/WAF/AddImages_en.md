# AddImages

Add images to library (batch + fetch original images for real size/format validation + set status=0 + return results one by one)

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/aiguard/atlases/{{atlas_id}}/images`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --atlas_id
    required    string    path    Image library ID
  --image_ids.[N]
    required    array<string>    body    List of image IDs to be added
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF AddImages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF AddImages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "image_ids": [
      {}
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
hcloud WAF AddImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].image_id
    string    Image ID
  results.[N].success
    boolean    Whether the addition was successful
  results.[N].error_msg
    string    Failure reason (e.g., image ID not found, size exceeded, format not supported)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "error_msg": "string",
      "image_id": "string",
      "success": true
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
