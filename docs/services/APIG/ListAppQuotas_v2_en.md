# ListAppQuotas

This API is used to query credential quotas. Fuzzy query by name is supported.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/app-quotas`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --name
    optional    string    query    Credential quota name.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListAppQuotas/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListAppQuotas/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListAppQuotas/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  quotas.[N].app_quota_id
    string    Credential quota ID.
  quotas.[N].bound_app_num
    integer    Number of applications bound to the quota policy.
  quotas.[N].call_limits
    integer    Maximum number of times a credential quota can be called.
  quotas.[N].create_time
    string    Creation time.
  quotas.[N].name
    string    Quota name. Enter 3 to 255 characters, starting with a letter. Only letters, digits, and underscores (_) are allowed.
  quotas.[N].remark
    string    Parameter description.
  quotas.[N].reset_time
    string    Time when the quota is reset for the first time. If this parameter is not specified, the time is calculated based on the first calling time by default.
  quotas.[N].time_interval
    integer    Time limit of a quota.
  quotas.[N].time_unit
    string    Time unit. The options are SECOND, MINUTE, HOUR, and DAY.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": [
    {
      "app_quota_id": "c900c5612dbe451bb43cbcc49cfaf2f3",
      "call_limits": 1000,
      "create_time": "2020-09-19T07:27:47Z",
      "name": "ClientQuota_demo",
      "reset_time": "2020-09-20 00:00:00 +0000 +0000",
      "time_interval": 1,
      "time_unit": "DAY"
    }
  ],
  "size": 1,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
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
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
