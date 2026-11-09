# ListTableLogs

This API is used to query table logs.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/tables/{{table_id}}/logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --table_id
    required    string    path    Table ID.
  --workspace_id
    required    string    path    Workspace ID.
  --limit
    required    integer    body    Number of records on each page.
  --query
    required    string    body    Retrieval query criteria. For details about the syntax, see the help documentation.
  --from
    optional    integer    body    Timestamp, in ms.
  --offset
    optional    integer    body    Page number.
  --script_params.[N].key
    optional    string    body    Key.
  --script_params.[N].value
    optional    string    body    Value.
  --to
    optional    integer    body    Timestamp, in ms.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListTableLogs/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListTableLogs/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "from": 0,
    "limit": 10,
    "offset": 10,
    "query": "* | select id, count",
    "script_params": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "to": 0
  },
  "path": {
    "project_id": "value",
    "table_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListTableLogs/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  schema.[N].name
    string    Field name.
  schema.[N].type
    string    **Definition**
    Data type.
    - **boolean**: boolean data
    - **byte**: byte data
    - **short**: short integer
    - **integer**: integer data
    - **long**: long integer
    - **float**: single-precision floating point
    - **half_float**: half-precision floating point
    - **scaled_float**: scaling floating point
    - **double**: double-precision floating point
    - **keyword**: keyword data
    - **text**: text data
    - **date**: date data
    - **ip**: IP addresses
    - **binary**: binary data
    - **object**: object data
    - **nested**: nested data
    
    **Constraints**
    N/A
    **Range**
    - **boolean**
    - **byte**
    - **short**
    - **integer**
    - **long**
    - **float**
    - **half_float**
    - **scaled_float**
    - **double**
    - **keyword**
    - **text**
    - **date**
    - **ip**
    - **binary**
    - **object**
    - **nested**
    
    **Default Value**
    N/A
  schema.[N].alias
    string    Field alias.
  datarows.[N].[N]
    array<string>    Data element.
  total
    integer    Total count of results
  size
    integer    Returned count of results
  results.[N].timestamp
    string    Timestamp.
  results.[N].data_source
    object    Data source.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datarows": [],
  "results": [],
  "schema": [
    {
      "name": "enterpriseProjectId",
      "type": "text"
    },
    {
      "name": "occurTime",
      "type": "long"
    },
    {
      "name": "hostUuid",
      "type": "text"
    },
    {
      "name": "cloudId",
      "type": "text"
    },
    {
      "name": "ipList",
      "type": "text"
    },
    {
      "name": "alarmCsn",
      "type": "text"
    },
    {
      "name": "__time",
      "type": "date"
    },
    {
      "name": "hostIp",
      "type": "text"
    },
    {
      "name": "alarmKey",
      "type": "text"
    },
    {
      "name": "region",
      "type": "text"
    },
    {
      "name": "projectId",
      "type": "text"
    },
    {
      "name": "hostName",
      "type": "text"
    },
    {
      "name": "severity",
      "type": "long"
    },
    {
      "name": "alarmVersion",
      "type": "text"
    },
    {
      "name": "agentUuid",
      "type": "text"
    },
    {
      "alias": "",
      "name": "dest_asset",
      "type": "text"
    },
    {
      "alias": "",
      "name": "ops",
      "type": "text"
    },
    {
      "alias": "",
      "name": "dest_asset.domain",
      "type": "text"
    },
    {
      "alias": "",
      "name": "appendInfo",
      "type": "text"
    }
  ],
  "size": 0,
  "total": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
