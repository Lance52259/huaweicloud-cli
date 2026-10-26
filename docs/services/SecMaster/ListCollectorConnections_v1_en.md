# ListCollectorConnections

This API is used to query the list of collection connections.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/connections`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --connection_type
    optional    string    query    **Definition**
    Connection type.
    - **FILTER**: filtering
    - **INPUT**: input
    - **OUTPUT**: output
    
    **Constraints**
    N/A
    **Range**
    - **FILTER**
    - **INPUT**
    - **OUTPUT**
    
    **Default Value**
    N/A
  --description
    optional    string    query    Description.
  --limit
    optional    integer    query    Number of records on each page.
  --offset
    optional    integer    query    Page number.
  --sort_dir
    optional    string    query    **Definition**
    Directory sorting.
    - **asc**: ascending order
    - **desc**: descending order
    
    **Constraints**
    N/A
    **Range**
    - **asc**
    - **desc**
    
    **Default Value**
    N/A
  --sort_key
    optional    string    query    Sorting field.
  --title
    optional    string    query    Title.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListCollectorConnections/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListCollectorConnections/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "connection_type": "value",
    "description": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "title": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListCollectorConnections/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Count.
  records.[N].channel_refer_count
    integer    Numerical value.
  records.[N].connection_id
    string    UUID
  records.[N].connection_type
    string    **Definition**
    Connection type.
    - **FILTER**: filtering
    - **INPUT**: input
    - **OUTPUT**: output
    
    **Constraints**
    N/A
    **Range**
    - **FILTER**
    - **INPUT**
    - **OUTPUT**
    
    **Default Value**
    N/A
  records.[N].description
    string    Description.
  records.[N].info
    string    Description.
  records.[N].module_id
    string    UUID
  records.[N].template_title
    string    Related title.
  records.[N].title
    string    Related title.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "records": [
    {
      "channel_refer_count": 3,
      "connection_id": "add4a241-f9c4-44fc-a6a9-d9e2e2b3db09",
      "connection_type": "INPUT",
      "description": "test-udp",
      "info": "server \njson",
      "module_id": "ed908d71-1d43-4047-8c78-54530e640c63",
      "template_title": "Tcp",
      "title": "mytcp"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
