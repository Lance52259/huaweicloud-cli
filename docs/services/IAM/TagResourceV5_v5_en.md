# TagResourceV5

This API is used to add tags to IAM resources.

- Service: IAM (IAM)
- API Version: v5
- Request: `POST /v5/{{resource_type}}/{{resource_id}}/tags/create`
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
  --tags.[N].tag_key
    optional    string    body    Tag key. The value can contain 1 to 64 characters. Letters, digits, spaces, and the following special characters are allowed: _.:=+-@. The key cannot start with a space or **\_sys\_** or end with a space.
  --tags.[N].tag_value
    optional    string    body    Tag value. The value can be an empty string or contain 0 to 128 characters. Letters, digits, spaces, and the following special characters are allowed: _.:/=+-@
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM TagResourceV5/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM TagResourceV5/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "tags": [
      {
        "tag_key": "string",
        "tag_value": "string"
      }
    ]
  },
  "path": {
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM TagResourceV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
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
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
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
### Error response example (HTTP 409)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
