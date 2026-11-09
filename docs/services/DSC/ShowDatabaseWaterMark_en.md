# ShowDatabaseWaterMark

This API is used to extract a data watermark.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sdg/database/watermark/extract`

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
    required    object    body    Data whose watermarks are to be extracted
  --watermark_key
    required    string    body    Watermark key
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DSC ShowDatabaseWaterMark --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC ShowDatabaseWaterMark --skeleton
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
hcloud DSC ShowDatabaseWaterMark --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  watermarks.[N]
    array<string>    List of watermarks extracted. The uploaded data may include different watermarks. All watermarks extracted are returned, and the number of watermarks cannot exceed 100.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "watermarks": [
    "watermark"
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
