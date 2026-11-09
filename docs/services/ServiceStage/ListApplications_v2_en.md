# ListApplications

This API is used to obtain all created applications.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cas/applications`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records to be displayed. If this parameter is specified, pagination query is performed. The value ranges from 0 to 100. If this parameter is not specified, no pagination query is performed. A maximum of 1000 records can be displayed.
  --offset
    optional    integer    query    Offset. Default value: 0.
  --order
    optional    string    query    Descending or ascending order. Default value: desc.
  --order_by
    optional    string    query    Sorting field. By default, query results are sorted by creation time. Enumerated values supported: create_time, name, and update_time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ServiceStage ListApplications/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ServiceStage ListApplications/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "order_by": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ServiceStage ListApplications/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of applications.
  applications.[N].component_count
    integer    Number of components.
  applications.[N].unified_model
    string    Whether to enable the unified model.
  applications.[N].id
    string    Application ID.
  applications.[N].name
    string    Application name.
  applications.[N].description
    string    App description.
  applications.[N].creator
    string    Creator.
  applications.[N].project_id
    string    Project ID.
  applications.[N].enterprise_project_id
    string    Enterprise project ID.
  applications.[N].create_time
    integer    Creation time.
  applications.[N].update_time
    integer    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "applications": [
    {
      "component_count": 0,
      "create_time": 1571110516233,
      "creator": "demo_user",
      "description": "application_description",
      "enterprise_project_id": "0",
      "id": "14356608-381b-4700-9b2b-0a2f115fd5b7",
      "name": "application_name",
      "project_id": "4c5fac143bc3459fae56789ead33a78a",
      "unified_model": null,
      "update_time": 1571110516233
    }
  ],
  "count": 1
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
