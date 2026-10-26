# ListPipes

This API is used to query the pipeline list.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/pipes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --limit
    optional    integer    query    **Definition**
    Data query limit.
    **Range**
    0-1000
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --pipe_id_in_query
    optional    string    query    Pipeline ID.
  --pipe_name_in_query
    optional    string    query    Pipeline name.
  --sort_dir
    optional    string    query    Sorting order. The value can be **ASC** or **DESC**.
  --sort_key
    optional    string    query    Sorting by attribute.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListPipes/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListPipes/v2 --skeleton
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
    "limit": 1,
    "offset": 1,
    "pipe_id_in_query": "value",
    "pipe_name_in_query": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListPipes/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Count.
  records.[N].project_id
    string    Project ID.
  records.[N].workspace_id
    string    UUID
  records.[N].pipe_id
    string    UUID
  records.[N].pipe_name
    string    Pipeline name.
  records.[N].pipe_alias
    string    Pipeline alias.
  records.[N].category
    string    **Definition**
    Pipeline directory.
    - **STREAMING_TO_INDEX**: writing data to indexes in streams
    - **STREAMING_TO_LAKE**: writing data to data lakes in streams
    - **STREAMING_TO_INDEX_LAKE**: writing data to indexes and data lakes in streams
    - **STREAMING**: transmitting data in streams
    
    **Constraints**
    N/A
    **Range**
    - **STREAMING_TO_INDEX**
    - **STREAMING_TO_LAKE**
    - **STREAMING_TO_INDEX_LAKE**
    - **STREAMING**
    
    **Default Value**
    N/A
  records.[N].directory
    string    Directory group.
  records.[N].description
    string    Pipeline description.
  records.[N].process_status
    string    **Definition**
    Job processing status.
    - **COMPLETED**: completed.
    - **CREATING**: being created
    - **UPDATING**: being updated
    - **DELETING**: being deleted
    - **UPDATING_FAILED**: update failed
    - **DELETING_FAILED**: deletion failed
    
    **Constraints**
    N/A
    **Range**
    - COMPLETED
    - CREATING
    - UPDATING
    - DELETING
    - UPDATING_FAILED
    - DELETING_FAILED
    
    **Default Value**
    N/A
  records.[N].process_error
    string    **Definition**
    Pipeline processing error.
    - **NONE**
    
    **Constraints**
    N/A
    **Range**
    - NONE
    
    **Default Value**
    N/A
  records.[N].owner_type
    string    **Definition**
    Pipeline owner type.
    - **SYSTEM**: system
    - **USER**: user
    - **CLOUD_LOG**: cloud logs
    
    **Constraints**
    N/A
    **Range**
    - SYSTEM
    - USER
    - CLOUD_LOG
    
    **Default Value**
    N/A
  records.[N].create_time
    integer    Timestamp, in ms.
  records.[N].update_time
    integer    Timestamp, in ms.
  records.[N].delete_time
    integer    Timestamp, in ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "records": [
    {
      "category": "STREAMING_TO_INDEX",
      "create_time": 1754998254580,
      "delete_time": 0,
      "description": "test123",
      "directory": "",
      "owner_type": "USER",
      "pipe_alias": "test",
      "pipe_id": "7bdb801d-a761-451e-97bb-5c1d172ee442",
      "pipe_name": "cp1_0812",
      "process_error": "NONE",
      "process_status": "COMPLETED",
      "project_id": "c796dfc5f1644915ae072b7642a2cd93",
      "update_time": 1768383768886,
      "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
