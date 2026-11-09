# ListStagePlugins

List Stage Plugins

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v1/{{domain_id}}/relation/stage-plugins`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --category
    optional    string    body    **Definition:**
    Pipeline type.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --cloud_id
    optional    string    body    **Definition:**
    Region ID.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --comp_extend_type
    optional    string    body    **Definition:**
    Component type.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --comp_id
    optional    string    body    **Definition:**
    Microservice ID.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --comp_name
    optional    string    body    **Definition:**
    Microservice name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --deploy_type
    optional    string    body    **Definition:**
    Deployment type.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --platform
    optional    string    body    **Definition:**
    Deployment platform.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --publish_tab
    optional    string    body    **Definition:**
    Whether to release the pipeline.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --strategy_id
    optional    string    body    **Definition:**
    Policy ID.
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

Run `hcloud CodeArtsPipeline ListStagePlugins --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListStagePlugins --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "category": "string",
    "cloud_id": "string",
    "comp_extend_type": "string",
    "comp_id": "string",
    "comp_name": "string",
    "deploy_type": "string",
    "platform": "string",
    "publish_tab": "string",
    "strategy_id": "string",
    "use_condition": "string"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline ListStagePlugins --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "full_stage_plugins_item_list": [
    {
      "addables": null,
      "business_type": "Build",
      "cloneable": false,
      "conditions": null,
      "disabled": false,
      "display_name": "Build",
      "editable": false,
      "plugins_list": [
        {
          "all_steps": null,
          "description": "CloudBuild capabilities can be called on the pipeline for building.CloudBuild provides an easy-to-use, cloud-based build platform that supports multiple programming languages, helping you achieve continuous delivery, with shorter delivery period and higher delivery efficiency. With CloudBuild, you can create, configure, and run build tasks with a few clicks. CloudBuild also supports automation of code retrieval, building, and packaging, as well as real-time status monitoring.",
          "disabled": false,
          "display_name": "CloudBuild",
          "group_name": null,
          "group_type": null,
          "icon_url": "/api/v1/*/common/get-plugin-icon?object_key=official_devcloud_cloudBuild-d81c87f9977d4923a546d067a0001914.png-ce8df55870164338a72d7e828a966a2a",
          "multi_step_editable": 0,
          "plugin_attribution": "official",
          "plugin_composition_type": "single",
          "plugin_name": "official_devcloud_cloudBuild",
          "runtime_attribution": "agent",
          "standard": true,
          "unique_id": "47d48e84-8a98-4ad1-8bc0-59c112a05c5b",
          "version_attribution": "formal"
        }
      ],
      "removable": false,
      "unique_id": "f44ca008-ae9b-45ee-905d-711429382c71"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
