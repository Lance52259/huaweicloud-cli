# CheckApiGroupsV2

This API is used to check whether the API group name exists.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/api-groups/check`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --group_name
    required    string    body    Name of the API group to be verified.
  --roma_app_id
    optional    string    body    Integration application ID.
    
     This parameter is mandatory for checking whether the group name is the same as that of an integrated application. If this parameter is not set, the system checks whether the global group name is the same as that of an integrated application by default.
```

## Examples

```bash
hcloud ROMA CheckApiGroupsV2 --cli-profile=profileName --project_id=value --instance_id=value --group_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.3201",
  "error_msg": "The API group name already exists"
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
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620ec"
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
