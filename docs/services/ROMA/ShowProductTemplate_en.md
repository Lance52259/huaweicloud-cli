# ShowProductTemplate



- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/link/instances/{{instance_id}}/product-templates/{{product_template_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --product_template_id
    required    integer    path    Product template ID.
```

## Examples

```bash
hcloud ROMA ShowProductTemplate --cli-profile=profileName --project_id=value --instance_id=value --product_template_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  created_datetime
    integer    Creation start time. The format is timestamp(ms) and the UTC time zone is used.
  created_user.user_id
    string    User ID (reserved).
  created_user.user_name
    string    Username.
  description
    string    Product template description.
  id
    integer    Product template ID.
  last_updated_datetime
    integer    Last modification time (timestamp, in milliseconds). The UTC time zone is used.
  last_updated_user.user_id
    string    User ID (reserved).
  last_updated_user.user_name
    string    Username.
  name
    string    Product template name.
  status
    integer    Status of a product template. The options are as follows: 0: enabled; 1: disabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "createdUser": {
    "user_id": null,
    "user_name": "user"
  },
  "created_datetime": 1607303564596,
  "description": "description",
  "id": 2235,
  "lastUpdatedUser": {
    "user_id": null,
    "user_name": "user"
  },
  "last_updated_datetime": 1607571061057,
  "name": "template",
  "status": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SCB.00000000",
  "error_msg": "Parameter is not valid for operation [romalink.link-producttemplate.query]. Parameter is [id]. Processor is [path].",
  "requestId": "cb39e78a-afd3-4e04-901d-70468b1c23dc-1619602712496-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ROMA.00110006",
  "error_msg": "The resource does not exist. Check whether the resource ID 1 is correct.",
  "requestId": "624c8be1-39b6-47b7-941d-c159aced368a-1619602544650-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ROMA.00110002",
  "error_msg": "The instance does not exist. project_id: 397cd10b30544c588b2f4a56d83856c4, instance_id: f3bb386a-23ec-47aa-9943-4c60ac658611",
  "request_id": "c8c06d0a-be92-4fdf-9d10-bc20131ab158-1619593104919-cnnorth7a-P-romalink-service01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
