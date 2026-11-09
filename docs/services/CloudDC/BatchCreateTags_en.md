# BatchCreateTags

This API is used to create resource tags in batches.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    Resource id
  --resource_type
    required    string    path    Resource type
  --tags.[N].key
    optional    string    body    Tag key. The value can contain up to 128 characters.
    The key must comply with the Huawei character set specifications.
  --tags.[N].value
    optional    string    body    Value. Each value can contain up to 255 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudDC BatchCreateTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudDC BatchCreateTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "tags": [
      {
        "key": "tag key",
        "value": "tag value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudDC BatchCreateTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
