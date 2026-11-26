# ListAsset

This API is used to query the asset list of a specified project on ModelArts.
It is used when you need to view, search for, and manage assets in the asset center. Before using this API, ensure that you have the access permission. The platform returns the list and total number of assets that meet the specified search criteria. If the request parameter format is incorrect or you do not have the required permissions, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/assets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --asset_capabilities
    optional    array<string>    query    **Definition**: Asset capabilities, represented as a list of free-form text strings (not a strict enumeration). The following convention values are recommended: **TextGeneration**, **ImageUnderstanding**, **ImageGeneration**, **VideoGeneration**, **AgenticRL**, or **Other**.
    **Constraints**: Each element can contain 1 to 40 characters. A maximum of 10 elements are supported.
  --asset_code
    optional    string    query    **Definition**: Asset code.
    **Constraints**: The value can contain 1 to 60 characters. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
    **Range**: N/A
    **Default Value**: N/A
  --asset_group_id
    optional    string    query    **Definition**: ID of the asset group to which an asset belongs. If this parameter is specified, all versions in the same asset library are filtered. If this parameter is not specified, major versions in all asset libraries are filtered.
    **Constraints**: The value can contain 1 to 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
    **Range**: N/A
    **Default Value**: N/A
  --asset_ids
    optional    array<string>    query    **Definition**: Asset ID.
    **Constraints**: 0 to 100 characters.
  --asset_name
    optional    string    query    **Definition**: Asset name. Only letters, digits, hyphens (-), underscores (_), periods (.), and spaces are allowed.
    **Constraints**: The value can contain 1 to 128 characters.
    **Range**: N/A
    **Default Value**: N/A
  --asset_scenes
    optional    array<string>    query    **Definition**: Asset scenario, for example, DeepThinking.
    **Constraints**: N/A
  --asset_series
    optional    string    query    **Definition**: Asset brand, for example, DeepSeek, Qwen, Wan, GPT, Llama, GLM, ERNIE, Mistral, Kimi, and others.
    **Constraints**: N/A
    **Range**: The value can contain 0 to 100 characters.
    **Default Value**: N/A
  --asset_source
    optional    string    query    **Definition**: Asset source.
    **Constraints**: N/A
    **Range**
    - **Preset**
    - **Publish**
    - **Import**
    **Default Value**: N/A
  --asset_source_type
    optional    string    query    **Definition**: User asset source.
    **Constraints**: The value can contain 1 to 60 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
    **Range**: **preset_train** (fine-tuning), **custom_train** (custom training), and **AgenticRL** (reinforcement learning)
    **Default Value**: N/A
  --asset_type
    optional    array<string>    query    **Definition**: Asset type.
    **Constraints**: The options are as follows:
    - **MODEL**
    - **TEMPLATE**
    - **DATASET**
    - **WORKFLOW**
    - **IMAGE**
    - **ALGORITHM**
    - **DATASET_TEMPLATE**
    - **DATA_OPERATOR**
    **Default Value**: N/A
  --asset_version
    optional    string    query    **Definition**: Asset version.
    **Constraints**: The value must be a number or in the format of x.y.z, where x, y, and z are all numbers.
    **Range**: N/A
    **Default Value**: N/A
  --creator
    optional    string    query    **Definition**: Asset creator.
    **Constraints**: The value can contain 1 to 512 characters.
    **Range**: N/A
    **Default Value**: N/A
  --data_source_id
    optional    string    query    **Definition**: Data source ID.
    **Constraints**: The value can contain 1 to 40 characters.
    **Range**: N/A
    **Default Value**: N/A
  --dataset_file_formats
    optional    array<string>    query    **Definition**: Dataset storage format, for example, JSONL, TXT, MOBI, EPUB, DOCX, or PDF.
    **Constraints**: N/A
  --dataset_schema_format
    optional    string    query    **Definition**: Dataset logic specification, for example, Pangu format.
    **Constraints**: The value can contain 1 to 40 characters.
    **Range**: N/A
    **Default Value**: N/A
  --dataset_sub_type
    optional    string    query    **Definition**: Dataset modal segmentation value, for example, semantic segmentation.
    **Constraints**: The value can contain 1 to 40 characters.
    **Range**: N/A
    **Default Value**: N/A
  --dataset_type
    optional    string    query    **Definition**: Dataset modality category, such as audio, images, or video.
    **Constraints**: The value can contain 1 to 40 characters.
    **Range**: N/A
    **Default Value**: N/A
  --dataset_usage
    optional    string    query    **Definition**: Dataset usage. The value can be **GENERAL** or **EVAL** (evaluation set).
    **Constraints**: The value can contain 1 to 40 characters.
    **Range**: N/A
    **Default Value**: N/A
  --filter_all_version
    optional    boolean    query    **Definition**: Whether to filter all versions.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --is_deleted
    optional    boolean    query    **Definition**: Whether to return soft-deleted assets.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: **false**
  --is_mine
    optional    boolean    query    **Definition**: Whether to filter user-created assets. The value is of the Boolean type. The value **true** indicates that user-created assets are queried. The value **false** indicates that all assets are queried.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --limit
    optional    integer    query    **Parameter description**: Limit, that is, the total number of records queried at a time. The value must consist of digits only.
    **Constraints**: N/A
    **Value range**: 1 to 1000.
    **Default value**: 100.
  --offset
    optional    integer    query    **Parameter description**: Offset, that is, the start position of the query. The value must consist of digits only.
    **Constraints**: N/A
    **Value range**: 0 to 100000000.
    **Default value**: 0.
  --parent_asset_id
    optional    string    query    **Definition**: Parent asset ID.
    **Constraints**: The value can contain 1 to 36 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
    **Range**: N/A
    **Default Value**: N/A
  --root_asset_id
    optional    string    query    **Definition**: Root asset ID.
    **Constraints**: The value can contain 1 to 36 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
    **Range**: N/A
    **Default Value**: N/A
  --sort_dir
    optional    string    query    **Parameter description**: Sorting direction.
    **Constraints**: N/A
    **Value range**: Enumerated values:
    - ASC: ascending order
    - DESC: descending order.
    **Default value**: DESC.
  --sort_key
    optional    string    query    **Parameter description**: Sorting field.
    **Constraints**: N/A
    **Value range**: Enumerated values:
    - created_at: creation time
    - updated_at: update time.
    **Default value**: created_at.
  --status
    optional    string    query    **Definition**: Asset status.
    **Constraints**: N/A
    **Range**
    - **online**
    - **offline**
    - **waiting**
    **Default Value**: N/A
  --support_actions
    optional    array<string>    query    **Definition**: List of operations supported by the asset, for example, **SFT** (supervised fine-tuning), **LORA** (LoRA fine-tuning), **ONLINE-DEPLOY** (real-time deployment), and **AgenticRL** (reinforcement learning).
    **Constraints**: Each element can contain 1 to 30 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed. A maximum of 10 elements are supported.
    **Range**: N/A
    **Default Value**: N/A
  --tag
    optional    array<string>    query    **Definition**: Tag used for asset retrieval. The condition varies depending on the asset type.
    - To match a key with a single value, use the format **key=value**.
    - To match a key with any of multiple values, use the format **key=value1|value2|value3**.
    - To match multiple conditions at the same time, use the format **key1=value1,key2=value2**.
    - To implement fuzzy match, use the format **key1%=value2** (right match) or **key2=%value2** (left match).
    **Constraints**: N/A
  --tag_mode
    optional    string    query    **Definition**: Tag combination mode.
    **Constraints**: N/A
    **Range**: **and** or **or**
    **Default Value**: **and**
  --with_actions
    optional    boolean    query    **Definition**: Whether the list query contains an action.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListAsset --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListAsset --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_capabilities": [
      "value1"
    ],
    "asset_code": "value",
    "asset_group_id": "value",
    "asset_ids": [
      "value1"
    ],
    "asset_name": "value",
    "asset_scenes": [
      "value1"
    ],
    "asset_series": "value",
    "asset_source": "value",
    "asset_source_type": "value",
    "asset_type": [
      "value1"
    ],
    "asset_version": "value",
    "creator": "value",
    "data_source_id": "value",
    "dataset_file_formats": [
      "value1"
    ],
    "dataset_schema_format": "value",
    "dataset_sub_type": "value",
    "dataset_type": "value",
    "dataset_usage": "value",
    "filter_all_version": true,
    "is_deleted": true,
    "is_mine": true,
    "limit": 1,
    "offset": 1,
    "parent_asset_id": "value",
    "root_asset_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "support_actions": [
      "value1"
    ],
    "tag": [
      "value1"
    ],
    "tag_mode": "value",
    "with_actions": true,
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Definition**: Total number of assets that meet the filter criteria.
    **Range**: N/A
  data.[N].asset_id
    string    **Definition**: Asset ID.
    **Range**: N/A
  data.[N].parent_asset_id
    string    **Definition**: Parent asset ID.
    **Range**: N/A
  data.[N].root_asset_id
    string    **Definition**: Root asset ID.
    **Range**: N/A
  data.[N].api_version
    string    **Definition**: Asset API version.
    **Range**: **v1** or **v2**
  data.[N].asset_name
    string    **Definition**: Asset name.
    **Range**: N/A
  data.[N].asset_group_id
    string    **Definition**: ID of the asset group to which the asset is to be added.
    **Range**: The value can contain 0 to 36 characters. It must be an existing group ID.
  data.[N].workspace_id
    string    **Definition**: Workspace ID. To obtain the value, click the target project name on the platform, and check the project settings page. If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
    **Range**: The value can contain 1 to 32 characters. Only letters and digits are allowed.
  data.[N].asset_type
    string    **Definition**: Asset type.
    **Range**
    - **TEMPLATE**
    - **DATASET**
    - **WORKFLOW**
    - **IMAGE**
    - **ALGORITHM**
    - **MODEL**
    - **DATASET_TEMPLATE**
  data.[N].sub_asset_type
    string    **Definition**: Asset subtype.
    **Range**: N/A
  data.[N].asset_desc
    string    **Definition**: Asset description.
    **Range**: N/A
  data.[N].asset_code
    string    **Definition**: Asset code.
    **Range**: The value can contain 1 to 60 characters. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
  data.[N].asset_version
    string    **Definition**: Asset version.
    **Range**: The value must be a number or in the format of x.y.z, where x, y, and z are numbers.
  data.[N].tags.{*}.[N]
    array<string>    **Definition**: Asset tag.
    **Constraints**: N/A
  data.[N].support_actions.[N]
    array<string>    **Definition**: List of operations supported by the asset, for example, **SFT** (supervised fine-tuning), **LORA** (LoRA fine-tuning), **ONLINE-DEPLOY** (real-time deployment), and **AgenticRL** (reinforcement learning).
    **Constraints**: N/A
  data.[N].asset_location
    string    **Definition**: Address for storing the asset file. The value can be an OBS URL or a relative path.
    **Range**: The value can contain 0 to 1,024 characters.
  data.[N].actions.[N].action_type
    string    **Definition**: Asset action type.
    **Range**: N/A
  data.[N].actions.[N].action_dir
    string    **Definition**: Address of the asset action configuration file.
    **Range**: N/A
  data.[N].status
    string    **Definition**: Asset status.
    **Range**
    - **online**
    - **offline**
    - **waiting**
  data.[N].dataset_usage
    string    **Definition**: Dataset usage.
    **Range**: The value can contain 1 to 40 characters.
  data.[N].dataset_file_formats.[N]
    array<string>    **Definition**: Dataset storage format, for example, JSONL, TXT, MOBI, EPUB, DOCX, or PDF.
    **Constraints**: The value can contain 1 to 40 characters.
  data.[N].dataset_type
    string    **Definition**: Dataset modality category, such as audio, images, or video.
    **Range**: 1 to 40 characters.
  data.[N].dataset_sub_type
    string    **Definition**: Dataset modal segmentation value, for example, semantic segmentation.
    **Range**: The value can contain 1 to 40 characters.
  data.[N].dataset_schema_format
    string    **Definition**: Dataset logic specification, for example, Pangu format.
    **Range**: The value can contain 1 to 40 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "asset_code": "Pangu-AIKits-ImageSearch-Large-Tagging",
      "asset_desc": "Pangu-AI Kits-ImageSearch-Large-Tagging models are available on ModelArts Studio for the first time.",
      "asset_location": "Pangu-AIKits-ImageSearch-Large-Tagging/0.1.7/models",
      "asset_name": "Pangu-AIKits-ImageSearch-Large-Tagging",
      "asset_type": "ImageSearch",
      "asset_version": "0.1.7",
      "sub_asset_type": ""
    },
    {
      "asset_code": "Pangu-AIKits-ImageSearch-Large-Tagging",
      "asset_location": "Pangu-AIKits-ImageSearch-Large-Tagging/0.1.7/models",
      "asset_name": "Pangu-AIKits-ImageSearch-Large-Tagging",
      "asset_type": "ImageSearch",
      "asset_version": "0.1.7",
      "sub_asset_type": ""
    },
    {
      "asset_code": "Pangu-AIKits-ImageSearch-Large-Tagging",
      "asset_desc": "Pangu-AI Kits-ImageSearch-Large-Tagging models are available on ModelArts Studio for the first time.",
      "asset_location": "Pangu-AIKits-ImageSearch-Large-Tagging/0.1.7/models",
      "asset_name": "Pangu-AIKits-ImageSearch-Large-Tagging",
      "asset_type": "ImageSearch",
      "asset_version": "0.1.7",
      "sub_asset_type": ""
    }
  ],
  "total_count": 100000000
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
