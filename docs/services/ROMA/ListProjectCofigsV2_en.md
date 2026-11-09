# ListProjectCofigsV2

This API is used to query the resource configurations and usage of an instance.


- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/project/configs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --limit
    optional    integer    query    Number of items displayed on each page.
  --offset
    optional    integer    query    Offset from which the query starts. If the offset is less than 0, the value is automatically converted to 0.
```

## Examples

```bash
hcloud ROMA ListProjectCofigsV2 --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  configs.[N]
    array<string>    Quota list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configs": [
    {
      "config_id": "9",
      "config_name": "API_VERSION_NUM_LIMIT",
      "config_time": "2019-02-12T19:42:19.914989Z",
      "config_value": "10",
      "remark": "xxx",
      "used": 0
    },
    {
      "config_id": "8",
      "config_name": "APIGROUP_DOMAIN_NUM_LIMIT",
      "config_time": "2019-02-12T19:42:19.914989Z",
      "config_value": "5",
      "remark": "xxx",
      "used": 0
    }
  ],
  "size": 2,
  "total": 43
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:instance_id. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620e"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
