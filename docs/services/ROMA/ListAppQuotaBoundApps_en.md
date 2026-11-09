# ListAppQuotaBoundApps

This API is used to query client applications bound to a client quota. Fuzzy match by client application name is supported.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/app-quotas/{{app_quota_id}}/bound-apps`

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
  --app_name
    optional    string    query    Client application name.
  --limit
    optional    integer    query    Number of items displayed on each page.
  --offset
    optional    integer    query    Offset from which the query starts. If the offset is less than 0, the value is automatically converted to 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListAppQuotaBoundApps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListAppQuotaBoundApps --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "app_quota_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListAppQuotaBoundApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  apps.[N].app_id
    string    Client application ID.
  apps.[N].app_key
    string    Client application key.
  apps.[N].app_quota_id
    string    Client quota ID.
  apps.[N].app_quota_name
    string    Quota name. The value contains 3 to 255 characters, including letters, digits, and underscores (_). The value must start with a letter.
  apps.[N].bound_time
    string    Time when the policy is bound to the API.
  apps.[N].name
    string    Client application name.
  apps.[N].register_time
    string    Creation time.
  apps.[N].remark
    string    Client application description.
  apps.[N].status
    integer    Status of the client application.
     - 1: enabled
     - 2: disabled
  apps.[N].update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apps": [
    {
      "app_id": "98df09fb-d459-4cbf-83a7-2b55ca6f3d5d",
      "app_key": "9b93db07-4634-4b7a-99d8-869933ed055d",
      "app_quota_name": "ClientQuota_demo",
      "bound_time": "2020-09-19T07:43:11Z",
      "name": "app-demo",
      "register_time": "2020-09-18T09:25:19Z",
      "status": 1,
      "update_time": "2020-09-18T09:25:19Z"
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
  "error_msg": "Invalid parameter value,parameterName:app_name. Please refer to the support documentation"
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
  "error_msg": "The App quota c900c5612dbe451bb43cbcc49cfaf2f3 does not exist"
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
