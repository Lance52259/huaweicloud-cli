# ListCollectorParsers

This API is used to query collection parsers.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/logstash/parsers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --description
    optional    string    query    Description.
  --limit
    optional    integer    query    Number of records on each page.
  --offset
    optional    integer    query    Page number.
  --query_type
    optional    string    query    **Definition**
    Query type.
    - **QUICK**: quick query
    - **GENERAL**: general query
    
    **Constraints**
    N/A
    **Range**
    - QUICK
    - GENERAL
    
    **Default Value**
    N/A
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
    optional    integer    query    Sorting field.
  --title
    optional    string    query    Title.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListCollectorParsers/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListCollectorParsers/v1 --skeleton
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
    "description": "value",
    "limit": 1,
    "offset": 1,
    "query_type": "value",
    "sort_dir": "value",
    "sort_key": 1,
    "title": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListCollectorParsers/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Count.
  records.[N].channel_refer_count
    integer    Numerical value.
  records.[N].description
    string    Description.
  records.[N].parser_id
    string    UUID
  records.[N].title
    string    Related title.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 4,
  "records": [
    {
      "channel_refer_count": 0,
      "description": "",
      "parser_id": "c6c4f2e7-efbd-49c0-a049-f459db92ae5a",
      "title": "test001"
    },
    {
      "channel_refer_count": 0,
      "description": "",
      "parser_id": "58b6a141-2672-4b2d-98ea-16612e7da9b3",
      "title": "gusb-test12"
    },
    {
      "channel_refer_count": 0,
      "description": "ASDFSADF",
      "parser_id": "8f5786c7-27ec-4b02-9dd8-c638018eea57",
      "title": "ASFDSADFSADF"
    },
    {
      "channel_refer_count": 0,
      "description": "",
      "parser_id": "d0c7fce6-72e0-4e8e-877f-b8496720bfe5",
      "title": "111111"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
