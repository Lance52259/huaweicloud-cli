# ListAppsV2

This API is used to query apps.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/apps`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --app_key
    optional    string    query    AppKey.
  --id
    optional    string    query    App ID.
  --limit
    optional    integer    query    Number of items displayed on each page.
  --name
    optional    string    query    App name.
  --offset
    optional    integer    query    Offset from which the query starts. If the offset is less than 0, the value is automatically converted to 0.
  --precise_search
    optional    string    query    Parameter name for exact matching. If multiple parameters need to support exact match, separate them with commas (,).
    
     Currently, only name is supported.
  --status
    optional    integer    query    App status.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListAppsV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListAppsV2 --skeleton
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
    "app_key": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "precise_search": "value",
    "status": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListAppsV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  apps.[N]
    array<string>    App list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apps": [
    {
      "app_key": "ee8f878c252747028f07eb116c2cd91b",
      "app_secret": "416b6b2a1d394111b9bc1df0e6842ab8",
      "app_type": "apig",
      "bind_num": 0,
      "creator": "USER",
      "id": "356de8eb7a8742168586e5daf5339965",
      "name": "app_demo",
      "register_time": "2020-08-03T13:09:13Z",
      "remark": "app example",
      "status": 1,
      "update_time": "2020-08-03T13:09:13Z"
    },
    {
      "app_key": "840b8b5b1efc4ec686639759c2c584da",
      "app_secret": "0a4e7035e81e424ab4c2c571980d5c6e",
      "bind_num": 3,
      "creator": "USER",
      "id": "9ed8b7fe84224de681e7d7a5587e76dc",
      "name": "app_001",
      "register_time": "2020-03-28T11:09:06Z",
      "status": 1,
      "update_time": "2020-05-27T10:38:03.133586Z"
    }
  ],
  "size": 2,
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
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
