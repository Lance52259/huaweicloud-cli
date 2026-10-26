# ListCollectorParserTemplate

This API is used to query the list of collection parser templates.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/logstash/parsers/templates`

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
    optional    string    query    Parser description.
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
    optional    string    query    Parser title.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListCollectorParserTemplate/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListCollectorParserTemplate/v1 --skeleton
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
    "sort_dir": "value",
    "sort_key": "value",
    "title": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListCollectorParserTemplate/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Count.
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
  "count": 11,
  "records": [
    {
      "description": "AWS ALB log",
      "parser_id": "aa598ec2-a0ad-42cd-91c0-bba2a0cdf0d8",
      "title": "AWS ALB log"
    },
    {
      "description": "Nginx log analysis",
      "parser_id": "7d9c9eda-9dc8-4551-ad9d-8e750395a846",
      "title": "Nginx log analysis"
    },
    {
      "description": "Analysis of LTS (LTS FLOW) log",
      "parser_id": "89630cfd-6a8e-45c7-8ead-146b6ae61b23",
      "title": "Analysis of LTS (LTS FLOW) log"
    },
    {
      "description": "Analysis of Anheng tamper-proof log",
      "parser_id": "4b1e289a-81b1-4ad4-aefc-f0081c655816",
      "title": "Analysis of Anheng tamper-proof log"
    },
    {
      "description": "Analysis of Netherhead Host Security Log",
      "parser_id": "ba81bbb0-0469-46d9-8e0c-b16cd2086cf9",
      "title": "Analysis of Netherhead Host Security Log"
    },
    {
      "description": "Analysis of Zhongchuang Anti-tampering Log",
      "parser_id": "aec160e5-051c-4dc4-ac98-c7275cfdd552",
      "title": "Analysis of Zhongchuang Anti-tampering Log"
    },
    {
      "description": "Analysis of Anheng WAF log",
      "parser_id": "cf3570a5-a195-4550-b796-7d2bcdd2897e",
      "title": "Analysis of Anheng WAF log"
    },
    {
      "description": "Analysis of Audit Log in Anheng Database",
      "parser_id": "03c247a2-d346-4033-b849-420460d4b539",
      "title": "Analysis of Audit Log in Anheng Database"
    },
    {
      "description": "Analysis of Anheng Audit Log",
      "parser_id": "a03d08c7-4eff-46d1-a63c-97f4cd3a1ae6",
      "title": "Analysis of Anheng Audit Log"
    },
    {
      "description": "Analysis of euleros system log",
      "parser_id": "49304666-bc4f-4140-9769-3704c726ebb7",
      "title": "Analysis of euleros system log"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
