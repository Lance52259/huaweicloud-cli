# ListProjectTags

This API is used to query tags of a specified project.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/tags`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Maximum records to be queried.
      - The value ranges from 1 to 100.
      - If this parameter is not transferred, the first 100 records are queried by default.
  --offset
    optional    integer    query    Index offset.
      - The query starts from the next piece of data indexed by this parameter. The value is 0 by default.
      - The value must be a positive integer.
```

## Examples

```bash
hcloud GaussDBforNoSQL ListProjectTags --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key1",
      "type": "user",
      "values": [
        "value1",
        "value2"
      ]
    },
    {
      "key": "key2",
      "type": "system",
      "values": [
        "value1",
        "value2"
      ]
    }
  ],
  "total_count": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
