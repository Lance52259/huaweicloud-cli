# ListCollectorConnections

This API is used to query the list of collection connections.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/connections`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud SecMaster ListCollectorConnections/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListCollectorConnections/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud SecMaster ListCollectorConnections/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
