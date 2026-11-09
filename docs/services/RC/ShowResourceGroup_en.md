# ShowResourceGroup

Query a resource group. The current user must have the resourcecenter:group:get permission.

- Service: RC (RC)
- API Version: v1
- Request: `GET /v1/resource-center/groups/{{group_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    Resource group ID
```

## Examples

```bash
hcloud RC ShowResourceGroup --cli-profile=profileName --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  group_id
    string    uuid
  domain_id
    string    -
  group_name
    string    -
  description
    string    -
  created
    string    -
  updated
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2024-01-17T09:39:19Z",
  "description": "My first resource group",
  "domain_id": "0075ed19-59dd-49be-961d-117bb6fbfd3e",
  "group_id": "6af96128-d58d-426c-91e0-b38144c0f112",
  "group_name": "Resource Group Name",
  "update_time": "2024-01-17T09:39:19Z"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
