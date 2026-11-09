# ListImages

Query image list under an image library (return thumbnail/original image pre-signed URLs based on status + status/message)

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/aiguard/atlases/{{atlas_id}}/images`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --atlas_id
    required    string    path    Image library ID
  --limit
    optional    integer    query    Number of items per page, 1~1000, default is 10
  --name
    optional    string    query    Image name (fuzzy match)
  --offset
    optional    integer    query    Pagination offset, default is 0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListImages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListImages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "atlas_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total count
  items.[N].image_id
    string    Image ID
  items.[N].name
    string    Image name
  items.[N].url
    string    Pre-signed download URL for viewing the image (GET)
  items.[N].create_time
    integer    Image creation time in milliseconds timestamp
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "create_time": 0,
      "image_id": "string",
      "name": "string",
      "url": "string"
    }
  ],
  "total": 0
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
