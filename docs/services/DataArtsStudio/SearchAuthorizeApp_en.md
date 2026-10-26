# SearchAuthorizeApp

This API is used to query the apps that have been authorized to an API.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/authorize/apis/{{api_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --api_id
    required    string    path    API ID.
  --limit
    optional    integer    query    Number of records to be queried, that is, Y records to be queried.
  --offset
    optional    integer    query    Query start coordinate, that is, skipping the first X records. The value can only be 0 or an integer multiple of limit. If the requirement is not met, the value is rounded down.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio SearchAuthorizeApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio SearchAuthorizeApp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "api_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio SearchAuthorizeApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of apps that match the query conditions
  records.[N].app_id
    string    App ID
  records.[N].app_name
    string    App name
  records.[N].instance_id
    string    Cluster instance ID
  records.[N].instance_name
    string    Cluster instance name
  records.[N].api_using_time
    integer    Expiry time
  records.[N].approval_time
    integer    Approval time
  records.[N].relationship_type
    string    Binding relationship
  records.[N].static_params.[N].para_name
    string    Static parameter name
  records.[N].static_params.[N].para_value
    string    Static parameter value
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "records": [
    {
      "api_using_time": 1580452617000,
      "app_id": "908489209a320df61607355c57c82882",
      "app_name": "app_demo",
      "approval_time": 1578897421000
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
