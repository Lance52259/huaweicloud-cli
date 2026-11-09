# ShowAppBoundAppQuota

This API is used to query quotas associated with a specified credential.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/apps/{{app_id}}/bound-quota`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    required    string    path    App ID.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
```

## Examples

```bash
hcloud APIG ShowAppBoundAppQuota/v2 --cli-profile=profileName --project_id=value --app_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  app_quota_id
    string    Credential quota ID.
  bound_app_num
    integer    Number of applications bound to the quota policy.
  call_limits
    integer    Maximum number of times a credential quota can be called.
  create_time
    string    Creation time.
  name
    string    Quota name. Enter 3 to 255 characters, starting with a letter. Only letters, digits, and underscores (_) are allowed.
  remark
    string    Parameter description.
  reset_time
    string    Time when the quota is reset for the first time. If this parameter is not specified, the time is calculated based on the first calling time by default.
  time_interval
    integer    Time limit of a quota.
  time_unit
    string    Time unit. The options are SECOND, MINUTE, HOUR, and DAY.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_quota_id": "c900c5612dbe451bb43cbcc49cfaf2f3",
  "bound_app_num": 0,
  "call_limits": 1000,
  "create_time": "2020-09-19T07:27:47Z",
  "name": "ClientQuota_demo",
  "remark": "remark",
  "reset_time": "2020-09-20 00:00:00 +0000 +0000",
  "time_interval": 1,
  "time_unit": "DAY"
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
  "error_code": "APIG.3002",
  "error_msg": "App 98df09fb-d459-4cbf-83a7-2b55ca6f3d5d does not exist"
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
