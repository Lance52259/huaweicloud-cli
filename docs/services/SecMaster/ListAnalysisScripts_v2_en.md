# ListAnalysisScripts

This API is used to query the list of analysis scripts.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/analysis-scripts`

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
  --sort_dir
    optional    string    query    Sorting order. The value can be **ASC** or **DESC**.
  --sort_key
    optional    string    query    Sorting by attribute.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListAnalysisScripts/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListAnalysisScripts/v2 --skeleton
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
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListAnalysisScripts/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Count.
  records.[N].script_id
    string    UUID
  records.[N].project_id
    string    Project ID.
  records.[N].workspace_id
    string    Workspace ID.
  records.[N].script_name
    string    Script name.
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
  records.[N].script_type
    string    **Definition**
    Analysis script type.
    - **SEC_MASTER_SQL** SecMaster SQL statements
    - **RETRIEVE_SQL**: retrieval SQL statements
    
    **Constraints**
    N/A
    **Range**
    - SEC_MASTER_SQL
    - RETRIEVE_SQL
    
    **Default Value**
    N/A
  records.[N].retrieve_table_id
    string    UUID
  records.[N].script
    string    Script content. Length: 1 to 10,240 characters.
  records.[N].owner
    string    IAM user ID.
  records.[N].script_params.[N].key
    string    Key.
  records.[N].script_params.[N].value
    string    Value.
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
  "count": 1,
  "records": [
    {
      "category": "ANALYSIS",
      "create_by": "31a71935020041eca4e5126652f2623e",
      "create_time": 1733281446572,
      "description": "",
      "directory": "",
      "owner": "",
      "project_id": "c796dfc5f1644915ae072b7642a2cd93",
      "script": "SELECT\n  severity,count(*) as total\nFROM\n  security_alert\nwhere\n  handle_status\u003c\u003e'Closed'\n  and is_deleted = 'false'\n  and not (\n\tdata_source.company_name in('Mt','AS')\n    or title like '%ap3%'\n  )\ngroup by severity",
      "script_id": "00ade29b-5f7f-41cc-bb28-19a30f2880cb",
      "script_name": "jiaoben-test99",
      "script_type": "SEC_MASTER_SQL",
      "update_by": "31a71935020041eca4e5126652f2623e",
      "update_time": 1733281468277,
      "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
