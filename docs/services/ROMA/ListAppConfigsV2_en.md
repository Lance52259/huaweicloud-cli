# ListAppConfigsV2

Querying Application Configurations

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/apps/configs`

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
    optional    string    query    Application ID
  --config_name
    optional    string    query    Application configuration name.
  --limit
    optional    integer    query    Number of items displayed on each page.
  --offset
    optional    integer    query    Offset from which the query starts. If the offset is less than 0, the value is automatically converted to 0.
  --roma_app_name
    optional    string    query    Application name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListAppConfigsV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListAppConfigsV2 --skeleton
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
    "config_name": "value",
    "limit": 1,
    "offset": 1,
    "roma_app_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListAppConfigsV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  configs.[N].app_id
    string    Application ID
  configs.[N].config_name
    string    Application configuration name.
  configs.[N].config_type
    string    Application configuration type.
  configs.[N].config_value
    string    Application configuration value.
  configs.[N].description
    string    Description of an application configuration.
  configs.[N].id
    string    Application configuration ID.
  configs.[N].update_time
    string    Time when the application configuration was updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configs": [
    {
      "app_id": "98df09fb-d459-4cbf-83a7-2b55ca6f3d5d",
      "config_name": "app-config-demo",
      "config_type": 1,
      "id": "a8bf4963c54544be81d5af4cc4630bde",
      "update_time": "2020-09-07T07:05:41Z"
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
  "error_msg": "Invalid parameter value,parameterName:config_name. Please refer to the support documentation"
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
