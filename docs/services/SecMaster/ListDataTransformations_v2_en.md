# ListDataTransformations

This API is used to query the list of data processing jobs.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/data-transformations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --data_transformation_id
    optional    string    query    Data conversion ID.
  --data_transformation_name
    optional    string    query    Data conversion name.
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
  --output_table_id
    optional    string    query    Output table ID.
  --sort_dir
    optional    string    query    Sorting order. The value can be **ASC** or **DESC**.
  --sort_key
    optional    string    query    Sorting by attribute.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListDataTransformations/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListDataTransformations/v2 --skeleton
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
    "data_transformation_id": "value",
    "data_transformation_name": "value",
    "limit": 1,
    "offset": 1,
    "output_table_id": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListDataTransformations/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Quantity.
  records.[N].data_transformation_id
    string    UUID
  records.[N].data_transformation_name
    string    Data conversion name.
  records.[N].script
    string    Job script.
  records.[N].status
    string    **Definition**
    Job status.
    - **ENABLED**
    - **DISABLED**
    
    **Constraints**
    N/A
    **Range**
    - ENABLED
    - DISABLED
    
    **Default Value**
    N/A
  records.[N].directory
    string    Directory group.
  records.[N].description
    string    Data conversion description.
  records.[N].job_mode
    string    **Definition**
    Job mode.
    - **STREAMING**: streaming processing
    - **BATCH**: batch processing
    - **SEARCH**: retrieval
    
    **Constraints**
    N/A
    **Range**
    - **STREAMING**
    - BATCH
    - SEARCH
    
    **Default Value**
    N/A
  records.[N].process_status
    string    **Definition**
    Job processing status.
    - **COMPLETED**: completed.
    - **CREATING**: being created
    - **UPDATING**: being updated
    - **ENABLING**: being enabled
    - **DISABLING**: being disabled
    - **DELETING**: being deleted
    - **CREATE_FAILED**: creation failed
    - **UPDATE_FAILED**: update failed
    - **ENABLE_FAILED**: enabling failed
    - **DISABLE_FAILED**: disabling failed
    - **DELETE_FAILED**: deletion failed
    - **RECOVERING**: being recovered
    
    **Constraints**
    N/A
    **Range**
    - COMPLETED
    - CREATING
    - UPDATING
    - ENABLING
    - DISABLING
    - DELETING
    - CREATE_FAILED
    - UPDATE_FAILED
    - ENABLE_FAILED
    - DISABLE_FAILED
    - DELETE_FAILED
    - RECOVERING
    
    **Default Value**
    N/A
  records.[N].process_error
    string    **Definition**
    Data processing error.
    - **NONE**
    
    **Constraints**
    N/A
    **Range**
    - NONE
    
    **Default Value**
    N/A
  records.[N].environment
    string    **Definition**
    Environment type.
    - **PROD**: production environment
    - **TEST**: test environment
    
    **Constraints**
    N/A
    **Range**
    - PROD
    - TEST
    
    **Default Value**
    N/A
  records.[N].output_table_id
    string    UUID
  records.[N].output_table_name
    string    Table name.
  records.[N].output_table_ids.[N]
    array<string>    UUID
  records.[N].output_table_names.[N]
    array<string>    Table name.
  records.[N].create_by
    string    Creator.
  records.[N].create_time
    integer    Timestamp, in ms.
  records.[N].update_by
    string    Updater.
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
      "create_by": "31a71935020041eca4e5126652f2623e",
      "create_time": 1709610513882,
      "data_transformation_id": "d42005ca-fe1d-45e0-ac0a-cf952a942f33",
      "data_transformation_name": "job_sec_hss_log",
      "delete_time": 0,
      "description": "HSS",
      "directory": "HSS",
      "environment": "PROD",
      "job_mode": "STREAMING",
      "output_table_id": "f0679e6b-f065-4f21-a742-487797a50e7f",
      "output_table_ids": [
        "f0679e6b-f065-4f21-a742-487797a50e7f"
      ],
      "output_table_name": "i_sec_hss_log",
      "output_table_names": [
        "i_sec_hss_log"
      ],
      "process_error": "NONE",
      "process_status": "COMPLETED",
      "script": "SELECT * FROM s_sec_hss_log",
      "status": "ENABLED",
      "update_by": "31a71935020041eca4e5126652f2623e",
      "update_time": 1768043760763
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
