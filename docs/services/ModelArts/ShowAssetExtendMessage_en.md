# ShowAssetExtendMessage

This API is used to obtain the YAML content in the README file of a specified asset on ModelArts.
It is used when you need to view the extended metadata of a preconfigured asset. You can use this API to parse and return the YAML segment in README. Before using this API, ensure that you have the project access permission and know the ID of the target asset. The platform reads the corresponding README file based on the asset ID, parses the YAML content in the file, and returns the content in JSON format. If the asset does not exist, the asset is not a preset asset, the README file is not found, or you do not have the required permissions, the API returns an error message or empty data.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/assets/{{asset_id}}/extend-message`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --asset_id
    required    string    path    **Parameter description**: asset ID.
    **Constraints**: 1 to 36 characters, including letters, digits, underscores (_), and hyphens (-).
    **Value range**: N/A
    **Default value**: N/A
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

```bash
hcloud ModelArts ShowAssetExtendMessage --cli-profile=profileName --project_id=value --asset_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  {*}
    object    Extended content of the asset in the README file.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "basic_info": [
    {
      "key": "model_type",
      "title": "Model Type",
      "value": "Image understanding"
    },
    {
      "key": "support_language",
      "title": "Languages",
      "value": "30+ languages"
    },
    {
      "key": "input_type",
      "title": "Input Type",
      "value": "Text + image"
    },
    {
      "key": "output_type",
      "title": "Output Type",
      "value": "Text"
    },
    {
      "key": "parameter_size",
      "title": "Parameter Size",
      "value": "30B"
    },
    {
      "key": "context_size",
      "title": "Context Length",
      "value": "32K"
    }
  ],
  "infer_feature": [
    {
      "card_specification": "Snt9b1/Snt9b2/Snt9b3",
      "features": [
        {
          "group": "inference_precision",
          "group_name": "Inference Precision",
          "icon": "asset-detail/modeldeploy-fp16.svg",
          "title": "Inference Precision",
          "value": "INT8"
        },
        {
          "group": "inference_framework",
          "group_name": "Inference Framework",
          "value": "Ascend-vLLM"
        },
        {
          "group": "card_type",
          "group_name": "PU Type",
          "value": "Snt9b1/Snt9b2/Snt9b3"
        },
        {
          "group": "card_num",
          "group_name": "Minimum Inference PUs",
          "value": 2
        }
      ]
    }
  ],
  "model_capability": [
    {
      "title": "Non-Thinking",
      "value": "Supported"
    },
    {
      "title": "Prefix Caching",
      "value": "Supported"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
