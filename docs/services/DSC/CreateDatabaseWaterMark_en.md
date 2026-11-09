# CreateDatabaseWaterMark

This API is used to dynamically inject a watermark into the JSON body.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sdg/database/watermark/embed`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --columns.[N].name
    required    string    body    Field name, which can contain a maximum of 256 characters.
  --columns.[N].primary_key
    required    boolean    body    Whether a field in the database table is a primary key.
  --columns.[N].type
    required    string    body    Field type.
  --data.[N].{*}
    required    object    body    Data to be watermarked
  --watermark_content
    required    string    body    Watermark content
  --watermark_key
    required    string    body    Watermark key
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DSC CreateDatabaseWaterMark --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC CreateDatabaseWaterMark --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "columns": [
      {
        "name": "string",
        "primary_key": true,
        "type": "INTEGER"
      }
    ],
    "data": [
      {
        "{*}": "value"
      }
    ],
    "watermark_content": "string",
    "watermark_key": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DSC CreateDatabaseWaterMark --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  marked_data.[N].{*}
    object    Watermarked data
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "marked_data": [
    {
      "item1": "test",
      "item2": 3
    },
    {
      "item1": "test",
      "item2": 5
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DSC.00000004",
  "error_msg": "Invalid parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
