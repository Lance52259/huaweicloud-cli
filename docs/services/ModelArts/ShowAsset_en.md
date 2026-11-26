# ShowAsset

This API is used to obtain details about a specified asset on ModelArts.
It is used when you need to view the complete metadata, storage location, supported operations, and extended information of an asset. Before using this API, ensure that you have the project access permission and know the ID of the target asset. The platform queries and returns the asset details based on the asset ID. If the asset does not exist or you do not have the required permissions, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/assets/{{asset_id}}`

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
hcloud ModelArts ShowAsset --cli-profile=profileName --project_id=value --asset_id=value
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
