# ListAppQuotaBoundApps

This API is used to query the credentials bound to a credential quota. Fuzzy match by credential name is supported.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/app-quotas/{{app_quota_id}}/bound-apps`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_quota_id
    required    string    path    Credential Quota ID
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --app_name
    optional    string    query    App credential name.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListAppQuotaBoundApps/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListAppQuotaBoundApps/v2 --skeleton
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
hcloud APIG ListAppQuotaBoundApps/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
    string    App credential ID.
  apps.[N].app_key
    string    Credential key.
  apps.[N].app_quota_id
    string    App credential quota ID.
  apps.[N].app_quota_name
    string    Quota name. Enter 3 to 255 characters, starting with a letter. Only letters, digits, and underscores (_) are allowed.
  apps.[N].bound_time
    string    Binding time.
  apps.[N].name
    string    App credential name.
  apps.[N].register_time
    string    Creation time.
  apps.[N].related_domain_id
    string    Domain ID related with the app.
  apps.[N].related_project_id
    string    Project ID related with the app.
  apps.[N].remark
    string    App credential description.
  apps.[N].status
    integer    Credential status:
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
      "related_domain_id": "567de8eb7a8742168586e5daf5339965",
      "related_project_id": "123de8eb7a8742168586e5daf5339965",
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
