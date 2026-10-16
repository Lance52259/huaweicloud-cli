# ListRetrieveScripts

This API is used to query the list of retrieval scripts.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/retrieve-scripts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --script_name
    optional    string    query    Script name.
  --sort_dir
    optional    string    query    Sorting order. The value can be **ASC** or **DESC**.
  --sort_key
    optional    string    query    Sorting by attribute.
  --table_id
    optional    string    query    Table ID.
```

## Examples

1. Run `hcloud SecMaster ListRetrieveScripts/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListRetrieveScripts/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "script_name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "table_id": "value"
  }
}
```

```bash
hcloud SecMaster ListRetrieveScripts/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  listcount
    integer    Count.
  records.[N].script_id
    string    UUID
  records.[N].project_id
    string    Project ID.
  records.[N].workspace_id
    string    Workspace ID.
  records.[N].script_name
    string    Script name.
  records.[N].table_id
    string    UUID
  records.[N].category
    string    **Definition**
    Script category.
    - **RETRIEVE**: retrieval
    - **ANALYSIS**: analysis
    
    **Constraints**
    N/A
    **Range**
    - RETRIEVE
    - ANALYSIS
    
    **Default Value**
    N/A
  records.[N].directory
    string    Script directory group name. Length: 1 to 256 characters.
  records.[N].description
    string    Script description. Length: 1 to 1,024 characters.
  records.[N].script
    string    Script content. Length: 1 to 10,240 characters.
  records.[N].create_by
    string    IAM user ID.
  records.[N].create_time
    integer    Timestamp, in ms.
  records.[N].update_by
    string    IAM user ID.
  records.[N].update_time
    integer    Timestamp, in ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "records": []
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
