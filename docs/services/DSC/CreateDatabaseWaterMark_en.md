# CreateDatabaseWaterMark

This API is used to dynamically inject a watermark into the JSON body.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sdg/database/watermark/embed`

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
    required    object    body    Data to be watermarked
  --watermark_content
    required    string    body    Watermark content
  --watermark_key
    required    string    body    Watermark key
```

## Examples

1. Run `hcloud DSC CreateDatabaseWaterMark --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC CreateDatabaseWaterMark --skeleton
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
    "watermark_content": "value",
    "watermark_key": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC CreateDatabaseWaterMark --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
