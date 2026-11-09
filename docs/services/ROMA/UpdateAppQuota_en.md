# UpdateAppQuota

Modifying a Client Quota

- Service: ROMA (ROMA)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apic/instances/{{instance_id}}/app-quotas/{{app_quota_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_quota_id
    required    string    path    Client quota ID.
  --instance_id
    required    string    path    Instance ID.
  --call_limits
    required    integer    body    Maximum number of times a client quota can be called.
  --name
    required    string    body    Quota name. The value contains 3 to 255 characters, including letters, digits, and underscores (_). The value must start with a letter.
  --time_interval
    required    integer    body    Unit of the time interval for throttling.
  --time_unit
    required    string    body    Time unit. The options are SECOND (second), MINUTE (minute), HOURE (hour), and DAY (day).
  --remark
    optional    string    body    Parameter description, which cannot contain < and >.
  --reset_time
    optional    string    body    Time when the quota is reset for the first time. If this parameter is not specified, the time is calculated based on the first calling time by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA UpdateAppQuota --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA UpdateAppQuota --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "call_limits": 0,
    "name": "string",
    "remark": "string",
    "reset_time": "string",
    "time_interval": 0,
    "time_unit": "SECOND"
  },
  "path": {
    "app_quota_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA UpdateAppQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  app_quota_id
    string    Client quota ID.
  bound_app_num
    integer    Number of applications bound to the quota policy.
  call_limits
    integer    Maximum number of times a client quota can be called.
  create_time
    string    Creation time.
  name
    string    Quota name. The value contains 3 to 255 characters, including letters, digits, and underscores (_). The value must start with a letter.
  remark
    string    Parameter description.
  reset_time
    string    Time when the quota is reset for the first time. If this parameter is not specified, the time is calculated based on the first calling time by default.
  time_interval
    integer    Time limit of a quota.
  time_unit
    string    Time unit. The options are SECOND (second), MINUTE (minute), HOURE (hour), and DAY (day).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_quota_id": "c900c5612dbe451bb43cbcc49cfaf2f3",
  "call_limits": 1000,
  "create_time": "2020-09-19T07:27:47Z",
  "name": "ClientQuota_demo",
  "reset_time": "2020-09-20 00:00:00",
  "time_interval": 1,
  "time_unit": "DAY"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.3325",
  "error_msg": "The API quota name already exists"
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
  "error_code": "APIG.3093",
  "error_msg": "App quota c900c5612dbe451bb43cbcc49cfaf2f3 does not exist"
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
