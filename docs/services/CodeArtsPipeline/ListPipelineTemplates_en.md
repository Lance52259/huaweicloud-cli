# ListPipelineTemplates

Querying the Pipeline Template List

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v5/{{tenant_id}}/api/pipeline-templates/list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --tenant_id
    required    string    path    TenantID
  --is_system
    optional    boolean    body    **Definition:**
    Whether the template is a system template.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: The template is a system template.
    - **false**: The template is not a system template.
    **Default value**:
    N/A
  --language
    optional    string    body    **Definition:**
    Template language.
    **Constraints**:
    N/A
    **Value range**:
    - **Java**.
    - **Python**.
    - **Node.js**.
    - **Go**.
    - **.NET**.
    - **cpp**.
    - **PHP**.
    - **Other**.
    - **None**.
    **Default value**:
    N/A
  --limit
    optional    integer    body    **Definition:**
    Number of records of each query.
    **Constraints**:
    N/A
    **Value range**:
    The value is no less than **0**.
    **Default value**:
    **10**.
  --name
    optional    string    body    **Parameter description**:
    Template name.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --offset
    optional    integer    body    **Parameter description**:
    Offset, which is the position where the query starts.
    **Constraints**:
    None.
    **Value range**:
    The value is no less than **0**.
    **Default value**:
    The default value is **0**.
  --sort_dir
    optional    string    body    **Definition:**
    (Optional) Sorting type.
    **Constraints**:
    N/A
    **Value range**:
    - **asc**: by sorting field in ascending order.
    - **desc**: by sorting field in descending order.
    **Default value**:
    N/A
  --sort_key
    optional    string    body    **Definition:**
    (Optional) Field for sorting.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline ListPipelineTemplates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListPipelineTemplates --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_system": true,
    "language": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  },
  "path": {
    "tenant_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline ListPipelineTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 3,
  "offset": 0,
  "templates": [
    {
      "create_time": 1671172288000,
      "creator_id": "Cloud Pipeline",
      "creator_name": "Cloud Pipeline",
      "description": "Serverless-maven template",
      "domain_id": "Cloud Pipeline",
      "icon": "maven60",
      "id": "e908740fe06e44a28f30c0f3c81b2ad5",
      "is_collect": true,
      "is_show_source": null,
      "is_system": true,
      "language": "Java",
      "manifest_version": "3.0",
      "name": "Serverless-maven",
      "region": "Cloud Pipeline",
      "stages": [
        {
          "name": "Build",
          "sequence": 0
        },
        {
          "name": "Deploy",
          "sequence": 1
        }
      ],
      "update_time": 1677640980000,
      "updater_id": "e908740fe06e44a28f30c0f3c81b2ad5"
    },
    {
      "create_time": 1671172288000,
      "creator_id": "Cloud Pipeline",
      "creator_name": "Cloud Pipeline",
      "description": "Node build",
      "domain_id": "Cloud Pipeline",
      "icon": "npm60",
      "id": "ac3b3b9a6cb64ef6b732c8f8459ab578",
      "is_collect": true,
      "is_show_source": null,
      "is_system": true,
      "language": "Node.js",
      "manifest_version": "3.0",
      "name": "Node build",
      "region": "Cloud Pipeline",
      "stages": [
        {
          "name": "Build",
          "sequence": 0
        }
      ],
      "update_time": 1677640980000,
      "updater_id": "ac3b3b9a6cb64ef6b732c8f8459ab578"
    },
    {
      "create_time": 1680769082000,
      "creator_id": "system",
      "creator_name": "system",
      "description": "Get started",
      "domain_id": "Cloud Pipeline",
      "icon": null,
      "id": "8ea4d170ba0d45d9b1b647a9780ebcf8",
      "is_collect": false,
      "is_show_source": null,
      "is_system": true,
      "language": "java",
      "manifest_version": "3.0",
      "name": "Get started",
      "region": "Cloud Pipeline",
      "stages": [
        {
          "name": "Check",
          "sequence": 0
        },
        {
          "name": "Build",
          "sequence": 1
        },
        {
          "name": "Deploy",
          "sequence": 2
        }
      ],
      "update_time": 1680770243000,
      "updater_id": "Cloud Pipeline"
    }
  ],
  "total": 19
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
