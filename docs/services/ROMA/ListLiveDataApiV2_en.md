# ListLiveDataApiV2

This API is used to obtain all backend APIs of an instance.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/livedata-apis`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --app_id
    optional    string    query    ID of the integration application to which the backend API belongs.
  --app_name
    optional    string    query    Name of the integration application to which the backend API belongs.
  --limit
    optional    integer    query    Number of items displayed on each page.
  --name
    optional    string    query    Backend API name.
  --offset
    optional    integer    query    Offset from which the query starts. If the offset is less than 0, the value is automatically converted to 0.
  --path
    optional    string    query    Backend API request path.
  --precise_search
    optional    string    query    Parameter name for exact matching. If multiple parameters need to support exact match, separate them with commas (,).
    
     Currently, name, path, and status are supported.
  --status
    optional    string    query    Backend API status. The value can be 1, 3, or 4, indicating to be developed, developing, and deployed, respectively.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListLiveDataApiV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListLiveDataApiV2 --skeleton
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
    "app_id": "value",
    "app_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "path": "value",
    "precise_search": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListLiveDataApiV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  apis.[N]
    array<string>    Backend API details.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apis": [
    {
      "content_type": "json",
      "created_time": "2020-09-18T09:25:59Z",
      "description": "",
      "id": "bd42841c20184da6bbf457c6d8a06e37",
      "instance": "f0fa1789-3b76-433b-a787-9892951c620e",
      "method": "GET",
      "modified_time": "2020-09-18T09:37:28Z",
      "name": "livedata_api_demo",
      "parameters": [],
      "path": "/test/function",
      "return_format": false,
      "roma_app_id": "98df09fb-d459-4cbf-83a7-2b55ca6f3d5d",
      "roma_app_name": "app-demo",
      "scripts": [],
      "status": 1,
      "type": "",
      "version": "1.0.1"
    }
  ],
  "size": 1,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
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
