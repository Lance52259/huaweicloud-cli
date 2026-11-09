# ListResourceTagsV5

This API is used to obtain all tags of a specified resource.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/{{resource_type}}/{{resource_id}}/tags`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resource_id
    required    string    path    Resource ID. The value contains 1 to 64 characters, including only letters, digits, and hyphens (-).
  --resource_type
    required    string    path    Resource type. The value can be **trust agency**, **user**, or **provider**.
```

## Examples

```bash
hcloud IAM ListResourceTagsV5/v5 --cli-profile=profileName --resource_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].tag_key
    string    Tag key. The value can contain 1 to 64 characters. Letters, digits, spaces, and the following special characters are allowed: _.:=+-@. The key cannot start with a space or **\_sys\_** or end with a space.
  tags.[N].tag_value
    string    Tag value. The value can be an empty string or contain 0 to 128 characters. Letters, digits, spaces, and the following special characters are allowed: _.:/=+-@
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "tag_key": "key",
      "tag_value": "value"
    }
  ]
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
