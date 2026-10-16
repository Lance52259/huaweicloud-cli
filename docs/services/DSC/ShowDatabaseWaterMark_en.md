# ShowDatabaseWaterMark

This API is used to extract a data watermark.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sdg/database/watermark/extract`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DSC ShowDatabaseWaterMark --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC ShowDatabaseWaterMark --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "columns": [
      {
        "name": "value",
        "primary_key": true,
        "type": "value"
      }
    ],
    "data": [
      {
        "{*}": "value"
      }
    ],
    "watermark_key": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC ShowDatabaseWaterMark --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
