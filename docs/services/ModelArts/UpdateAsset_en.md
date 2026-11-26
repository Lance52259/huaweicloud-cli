# UpdateAsset

This API is used to modify the attributes of a specified asset on ModelArts, including the asset name, description, series, capability, enabling status, tag, and customized attributes.
It is used when you need to modify the metadata of an existing asset or adjust the asset status. Before using this API, ensure that you have the project access permission and know the ID of the target asset. The platform verifies the existence and ownership of the asset and applies the update to the target asset and the assets in the same group. If the asset does not exist, the asset is a preset asset and cannot be modified, or you do not have the required permissions, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/assets/{{asset_id}}`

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
  --asset_capabilities.[N]
    optional    array<string>    body    **Definition**: Asset capabilities, represented as a list of free-form text strings (not a strict enumeration). The following convention values are recommended: **TextGeneration**, **ImageUnderstanding**, **ImageGeneration**, **VideoGeneration**, **AgenticRL**, or **Other**.
    **Constraints**: Each element can contain 1 to 40 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed. A maximum of 10 elements are supported.
  --asset_desc
    optional    string    body    **Definition**: Asset description.
    **Constraints**: The value can contain 0 to 512 characters and cannot contain angle brackets (< or >).
    **Range**: N/A
    **Default Value**: N/A
  --asset_group_desc
    optional    string    body    **Definition**: Asset group description.
    **Constraints**: The value can contain 0 to 512 characters and cannot contain angle brackets (< or >).
    **Range**: N/A
    **Default Value**: N/A
  --asset_name
    optional    string    body    **Definition**: Asset name.
    **Constraints**: The value can contain 1 to 128 characters. Only Chinese characters, letters, digits, hyphens (-), and underscores (_) are allowed.
    **Range**: N/A
    **Default Value**: N/A
  --asset_series
    optional    string    body    **Definition**: Asset brand, for example, DeepSeek, Qwen, Wan, GPT, Llama, GLM, ERNIE, Mistral, Kimi, and others.
    **Constraints**: The value can contain 1 to 40 characters.
    **Range**: N/A
    **Default Value**: N/A
  --enabled
    optional    boolean    body    **Definition**: Whether the asset is available.
    **Constraints**: N/A
    **Range**
    - **true**: available
    - **false**: unavailable
    **Default Value**: N/A
  --is_deleted
    optional    boolean    body    **Definition**: Whether the dataset is soft deleted.
    **Constraints**: N/A
    **Range**:
    **true**: deleted
    **false**: not deleted
    **Default Value**: N/A
  --properties.arguments.[N].arg_display_type
    optional    string    body    **Definition**: Parameter frontend component type.
  --properties.arguments.[N].asset_codes
    optional    string    body    **Definition**: Asset code. This parameter is available when **type** is set to **large_model**. Use commas (,) to separate multiple asset codes.
  --properties.arguments.[N].asset_types
    optional    string    body    **Definition**: Asset type. This parameter is available when **type** is set to **large_model**. Use commas (,) to separate multiple asset types.
  --properties.arguments.[N].between
    optional    boolean    body    **Definition**: Whether the value is of the interval type.
  --properties.arguments.[N].dataset_catalog.[N]
    optional    array<string>    body    **Definition**: Dataset source. This parameter is available when **type** is set to **dataset**.
  --properties.arguments.[N].default_value
    optional    string    body    **Definition**: Default parameter value, which must be provided for mandatory parameters that are invisible to users.
  --properties.arguments.[N].depend_args.[N].key
    optional    string    body    **Definition**: Key value of the dependency parameter.
  --properties.arguments.[N].depend_args.[N].value
    optional    string    body    **Definition**: Value of the dependency parameter. Use commas (,) to separate multiple values.
  --properties.arguments.[N].items.[N].name
    optional    string    body    **Definition**: Parameter name.
  --properties.arguments.[N].items.[N].tips
    optional    string    body    **Definition**: Parameter description.
  --properties.arguments.[N].items.[N].value
    optional    string    body    **Definition**: Parameter value.
  --properties.arguments.[N].key
    optional    string    body    **Definition**: Parameter key.
  --properties.arguments.[N].max
    optional    number    body    **Definition**: Maximum value of a parameter. This parameter is mandatory for numeric parameters.
  --properties.arguments.[N].min
    optional    number    body    **Definition**: Minimum value of a parameter. This parameter is mandatory for numeric parameters.
  --properties.arguments.[N].name
    optional    string    body    **Definition**: Parameter name.
  --properties.arguments.[N].required
    optional    boolean    body    **Definition**: Whether the parameter is mandatory. The default value is **false**.
  --properties.arguments.[N].sub_asset_type
    optional    string    body    **Definition**: Sub-asset type of a model. This parameter is available when **type** is set to **large_model**.
  --properties.arguments.[N].task_category.[N]
    optional    array<string>    body    **Definition**: Task type supported by the dataset. This parameter is available when **type** is set to **dataset**.
  --properties.arguments.[N].tips
    optional    string    body    **Definition**: Parameter description.
  --properties.arguments.[N].type
    optional    string    body    Operator parameter type, indicating the data type of the parameter value, which can be:
    - **INT**
    - **FLOAT**
    - **STRING**
    - **ENUM**
    - **LIST**
    - **BOOLEAN**
    - **LARGE_MODEL**
    - **OBS**
    - **LABEL_FILTER**
    - **DATASET**
    - **DYNAMIC_INPUT_LIST**
    - **PROMPT**
    - **OUTPUT_TASK_CATEGORY**
  --properties.arguments.[N].visible
    optional    boolean    body    **Definition**: Whether this parameter is displayed on the GUI for users to configure. The default value is **true**.
  --properties.data_copyright
    optional    string    body    **Definition**: Dataset copyright information, including the dataset information, license, and address.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --properties.dataset_num
    optional    integer    body    **Definition**: Number of records in the dataset.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --properties.dataset_size
    optional    integer    body    **Definition**: Total size of asset files in the dataset.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --properties.manifest_file_path
    optional    string    body    **Definition**: Dataset index file address.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --properties.prompt_config
    optional    string    body    **Definition**: Relative address of the dataset evaluation template.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --properties.updater
    optional    string    body    **Definition**: Dataset modifier information.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --status
    optional    string    body    **Definition**: Dataset online/offline status.
    **Constraints**: N/A
    **Range**
    - **online**
    - **offline**
    - **waiting**
    **Default Value**: N/A
  --tags.{*}.[N]
    optional    array<string>    body    **Definition**: Asset tag.
    **Constraints**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts UpdateAsset --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts UpdateAsset --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "asset_capabilities": [
      {}
    ],
    "asset_desc": "string",
    "asset_group_desc": "string",
    "asset_name": "string",
    "asset_series": "DeepSeek,Qwen,Wan,GPT,Llama,GLM,ERNIE,Mistral,Kimi,Other",
    "enabled": true,
    "is_deleted": true,
    "properties": {
      "arguments": [
        {
          "arg_display_type": "string",
          "asset_codes": "string",
          "asset_types": "string",
          "between": true,
          "dataset_catalog": [
            {}
          ],
          "default_value": "string",
          "depend_args": [
            {
              "key": "string",
              "value": "string"
            }
          ],
          "items": [
            {
              "name": "string",
              "tips": "string",
              "value": "string"
            }
          ],
          "key": "string",
          "max": 0,
          "min": 0,
          "name": "string",
          "required": true,
          "sub_asset_type": "string",
          "task_category": [
            {}
          ],
          "tips": "string",
          "type": "INT",
          "visible": true
        }
      ],
      "data_copyright": "string",
      "dataset_num": 0,
      "dataset_size": 0,
      "manifest_file_path": "string",
      "prompt_config": "string",
      "updater": "string"
    },
    "status": "online",
    "tags": {
      "{*}": [
        {}
      ]
    }
  },
  "path": {
    "asset_id": "value",
    "project_id": "value"
  },
  "query": {
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts UpdateAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  asset_id
    string    **Definition**: Asset ID.
    **Range**: N/A
  parent_asset_id
    string    **Definition**: Parent asset ID.
    **Range**: N/A
  root_asset_id
    string    **Definition**: Root asset ID.
    **Range**: N/A
  api_version
    string    **Definition**: Asset API version.
    **Range**: **v1** or **v2**
  asset_name
    string    **Definition**: Asset name.
    **Range**: N/A
  asset_group_id
    string    **Definition**: ID of the asset group to which the asset is to be added.
    **Range**: The value can contain 0 to 36 characters. It must be an existing group ID.
  workspace_id
    string    **Definition**: Workspace ID. To obtain the value, click the target project name on the platform, and check the project settings page. If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
    **Range**: The value can contain 1 to 32 characters. Only letters and digits are allowed.
  asset_type
    string    **Definition**: Asset type.
    **Range**
    - **TEMPLATE**
    - **DATASET**
    - **WORKFLOW**
    - **IMAGE**
    - **ALGORITHM**
    - **MODEL**
    - **DATASET_TEMPLATE**
  sub_asset_type
    string    **Definition**: Asset subtype.
    **Range**: N/A
  asset_desc
    string    **Definition**: Asset description.
    **Range**: N/A
  asset_code
    string    **Definition**: Asset code.
    **Range**: The value can contain 1 to 60 characters. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
  asset_version
    string    **Definition**: Asset version.
    **Range**: The value must be a number or in the format of x.y.z, where x, y, and z are numbers.
  tags.{*}.[N]
    array<string>    **Definition**: Asset tag.
    **Constraints**: N/A
  support_actions.[N]
    array<string>    **Definition**: List of operations supported by the asset, for example, **SFT** (supervised fine-tuning), **LORA** (LoRA fine-tuning), **ONLINE-DEPLOY** (real-time deployment), and **AgenticRL** (reinforcement learning).
    **Constraints**: N/A
  asset_location
    string    **Definition**: Address for storing the asset file. The value can be an OBS URL or a relative path.
    **Range**: The value can contain 0 to 1,024 characters.
  actions.[N].action_type
    string    **Definition**: Asset action type.
    **Range**: N/A
  actions.[N].action_dir
    string    **Definition**: Address of the asset action configuration file.
    **Range**: N/A
  status
    string    **Definition**: Asset status.
    **Range**
    - **online**
    - **offline**
    - **waiting**
  dataset_usage
    string    **Definition**: Dataset usage.
    **Range**: The value can contain 1 to 40 characters.
  dataset_file_formats.[N]
    array<string>    **Definition**: Dataset storage format, for example, JSONL, TXT, MOBI, EPUB, DOCX, or PDF.
    **Constraints**: The value can contain 1 to 40 characters.
  dataset_type
    string    **Definition**: Dataset modality category, such as audio, images, or video.
    **Range**: 1 to 40 characters.
  dataset_sub_type
    string    **Definition**: Dataset modal segmentation value, for example, semantic segmentation.
    **Range**: The value can contain 1 to 40 characters.
  dataset_schema_format
    string    **Definition**: Dataset logic specification, for example, Pangu format.
    **Range**: The value can contain 1 to 40 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asset_code": "Pangu-AIKits-ImageSearch-Large-Tagging",
  "asset_desc": "Pangu-AI Kits-ImageSearch-Large-Tagging models are available on ModelArts Studio for the first time.",
  "asset_location": "Pangu-AIKits-ImageSearch-Large-Tagging/0.1.7/models",
  "asset_name": "Pangu-AIKits-ImageSearch-Large-Tagging",
  "asset_type": "ImageSearch",
  "asset_version": "0.1.7",
  "sub_asset_type": ""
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
