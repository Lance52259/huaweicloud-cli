# ListApis

This API is used to query the API list.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/apis`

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
  --x-return-publish-messages
    optional    string    header    Specifies whether to return the publishing information of the exclusive API.
  --api_type
    optional    string    query    API type.
  --create_user
    optional    string    query    Create a user fuzzy query based on the API.
  --description
    optional    string    query    Fuzzy query based on the API description.
  --end_time
    optional    string    query    End time, for example, 2024-04-05T15:59:59.998Z. APIs are filtered based on the API creation time.
  --limit
    optional    integer    query    Number of records to be queried, that is, Y records to be queried.
  --name
    optional    string    query    Fuzzy query based on the API name.
  --offset
    optional    integer    query    Query start coordinate, that is, skipping the first X records. The value can only be 0 or an integer multiple of limit. If the requirement is not met, the value is rounded down.
  --publish_status
    optional    string    query    API release status.
  --start_time
    optional    string    query    Specifies the start time, for example, 2024-02-24T16:00:00.000Z, based on the API creation time.
  --table_name
    optional    string    query    Fuzzy query based on the database table name used by the API.
  --tags
    optional    array<string>    query    Tag
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListApis --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListApis --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "api_type": "value",
    "create_user": "value",
    "description": "value",
    "end_time": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "publish_status": "value",
    "start_time": "value",
    "table_name": "value",
    "tags": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListApis --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of APIs
  records.[N].id
    string    API ID
  records.[N].name
    string    API name
  records.[N].group_id
    string    API group ID of the shared version API
  records.[N].description
    string    API description
  records.[N].status
    string    API status of the shared version API
  records.[N].debug_status
    string    API debugging status of the shared version API
  records.[N].publish_messages.[N].id
    string    Publish ID
  records.[N].publish_messages.[N].api_id
    string    API ID
  records.[N].publish_messages.[N].instance_id
    string    Cluster ID
  records.[N].publish_messages.[N].instance_name
    string    Cluster name
  records.[N].publish_messages.[N].api_status
    string    API status
  records.[N].publish_messages.[N].api_debug
    string    API debugging status
  records.[N].type
    string    API type
  records.[N].manager
    string    API reviewer
  records.[N].create_user
    string    API creator
  records.[N].create_time
    integer    API creation time
  records.[N].authorization_status
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "records": [
    {
      "create_time": 1579162215000,
      "debug_status": "API_DEBUG_WAITING",
      "description": "api description",
      "id": "fd0beac79418d65e3b3ed24a6e53b24b",
      "manager": "admin",
      "name": "testApi",
      "status": "API_STATUS_CREATED",
      "type": "API_SPECIFIC_TYPE_REGISTER"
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
