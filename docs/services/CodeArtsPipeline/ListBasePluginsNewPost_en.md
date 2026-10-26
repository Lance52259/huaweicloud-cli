# ListBasePluginsNewPost

List Base Plugins New Post

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v1/{{domain_id}}/relation/plugins`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --limit
    required    integer    query    Limit
  --offset
    required    integer    query    Offset
  --business_type
    optional    string    body    **Definition:**
    Service type.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --input_repo_type
    optional    string    body    **Definition:**
    Source code repository type, such as CodeArts Repo, GitLab, and GitHub.
    **Constraints**:
    N/A
    **Value range**:
    - **CodeArts Repo**.
    - **Gitee**.
    - **GitHub**.
    - **GitCode**.
    - **GitLab**.
    **Default value**:
    N/A
  --input_source_type
    optional    string    body    **Definition:**
    Single-source or multi-source.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --regex_name
    optional    string    body    **Definition:**
    Matching name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --use_condition
    optional    string    body    **Definition:**
    Whether the extension can be used by a pipeline or template.
    **Constraints**:
    N/A
    **Value range**:
    - **pipeline**: The extension can be used by a pipeline.
    - **template**: The extension can be used by a template.
    **Default value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline ListBasePluginsNewPost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListBasePluginsNewPost --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "business_type": "value",
    "input_repo_type": "value",
    "input_source_type": "value",
    "regex_name": "value",
    "use_condition": "value"
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline ListBasePluginsNewPost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "business_type": "Gate",
    "cloneable": false,
    "conditions": null,
    "disabled": false,
    "display_name": "CodeCheck",
    "editable": false,
    "plugins_list": [
      {
        "all_steps": null,
        "description": "",
        "disabled": false,
        "display_name": 1030,
        "group_name": null,
        "group_type": null,
        "icon_url": "",
        "location": "pipeline,service",
        "manifest_version": "3",
        "multi_step_editable": 1,
        "plugin_attribution": "custom",
        "plugin_composition_type": "single",
        "plugin_name": "132132132231",
        "publisher_unique_id": null,
        "runtime_attribution": "agent",
        "unique_id": "1bfe2cd6b6f44fe3a918768e0391144f",
        "version_attribution": "formal"
      },
      {
        "all_steps": null,
        "description": "test",
        "disabled": false,
        "display_name": "create_test_2",
        "group_name": null,
        "group_type": null,
        "icon_url": "",
        "location": "pipeline,service",
        "manifest_version": "3",
        "multi_step_editable": 1,
        "plugin_attribution": "custom",
        "plugin_composition_type": "multi",
        "plugin_name": "create_test_2",
        "publisher_unique_id": null,
        "runtime_attribution": "agent",
        "unique_id": "84b6d96b240644b8a9c529981759a6d2",
        "version_attribution": "formal"
      },
      {
        "all_steps": null,
        "description": "test",
        "disabled": false,
        "display_name": "create_test",
        "group_name": null,
        "group_type": null,
        "icon_url": "",
        "location": "pipeline,service",
        "manifest_version": "3",
        "multi_step_editable": 1,
        "plugin_attribution": "custom",
        "plugin_composition_type": "multi",
        "plugin_name": "create_test.plugin_draft",
        "publisher_unique_id": null,
        "runtime_attribution": "agent",
        "unique_id": "816c527f9ba34904b84823718633ecdf",
        "version_attribution": "draft"
      },
      {
        "all_steps": null,
        "description": "plugin_test",
        "disabled": false,
        "display_name": "plugin_version_test",
        "group_name": null,
        "group_type": null,
        "icon_url": "",
        "location": "pipeline,service",
        "manifest_version": "3",
        "multi_step_editable": 1,
        "plugin_attribution": "custom",
        "plugin_composition_type": "single",
        "plugin_name": "plugin_version_test",
        "publisher_unique_id": null,
        "runtime_attribution": "agent",
        "standard": true,
        "unique_id": "6e7a5fe5e7214ce6858087357a4bf79b",
        "version_attribution": "formal"
      }
    ],
    "removable": false,
    "unique_id": "032ad7e2-5e19-4e90-8517-0958deb89e12"
  },
  "limit": 4,
  "offset": 0,
  "total": 246
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
