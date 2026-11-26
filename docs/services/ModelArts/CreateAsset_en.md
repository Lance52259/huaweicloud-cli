# CreateAsset

This API is used to create an asset on ModelArts. You can create an independent asset or derive a new version based on the parent asset and add it to an existing asset group for version management.
It is used when you need to upload assets, such as custom models, datasets, and operators, to the platform for unified management. Before using this API, ensure that you have the project access permission and have prepared the asset metadata and storage path. After verifying the asset type, version uniqueness, and data validity, the platform adds the asset to the asset list and returns the asset ID. If the asset information is incomplete, a version conflict occurs, or you do not have the required permissions, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/assets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Storage-Token
    optional    string    header    **Definition**: Token of the OBS owner tenant.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
  --asset_version
    required    string    body    **Definition**: Asset version number.
    **Constraints**: The value is a number ranging from 0 to 99.
    **Range**: N/A
    **Default Value**: N/A
  --actions.[N].action_dir
    optional    string    body    **Definition**: Address of the asset action configuration file.
    **Constraints**: The value can contain 0 to 32 characters.
    **Range**: N/A
    **Default Value**: N/A
  --actions.[N].action_type
    optional    string    body    **Definition**: Asset action type.
    **Constraints**: The value can contain 0 to 32 characters.
    **Range**: N/A
    **Default Value**: N/A
  --api_version
    optional    string    body    **Definition**: Asset API version. The value is fixed at **v2**.
    **Constraints**: The value is fixed at **v2**.
    **Range**: **v2**
    **Default Value**: **v2**
  --asset_capabilities.[N]
    optional    array<string>    body    **Definition**: Asset capabilities, represented as a list of free-form text strings (not a strict enumeration). The following convention values are recommended: **TextGeneration**, **ImageUnderstanding**, **ImageGeneration**, **VideoGeneration**, or **Other**.
    **Constraints**: Each element can contain 1 to 40 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed. A maximum of 10 elements are supported.
  --asset_code
    optional    string    body    **Definition**: Asset code.
    **Constraints**: The value can contain 1 to 60 characters. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
    **Range**: N/A
    **Default Value**: N/A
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
  --asset_group_id
    optional    string    body    **Definition**: ID of the asset group to which the asset is to be added.
    **Constraints**: The value must be an existing group ID containing 1 to 36 characters.
    **Range**: N/A
    **Default Value**: N/A
  --asset_location
    optional    string    body    **Definition**: Address for storing the asset file. The value can be an OBS URL or a relative path.
    **Constraints**: The value can contain 0 to 1,024 characters.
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
  --asset_source
    optional    string    body    **Definition**: User asset source.
    **Constraints**: N/A
    **Range**
    - **Publish**
    - **Import**
    **Default Value**: N/A
  --asset_source_type
    optional    string    body    **Definition**: User asset source type.
    **Constraints**: N/A
    **Range**
    - **preset_train**: pre-training
    - **custom_train**: user training
    - **AgenticRL**: reinforcement learning
    - **DATA_CLEANING**
    - **DATA_IMPORT**
    - **DATA_ANNOTATION**
    **Default Value**: N/A
  --asset_type
    optional    string    body    **Definition**: Asset type.
    **Constraints**: This parameter is mandatory when **parent_asset_id** is not specified.
    **Range**
    - **MODEL**
    - **TEMPLATE**
    - **DATASET**
    - **WORKFLOW**
    - **IMAGE**
    - **ALGORITHM**
    - **DATASET_TEMPLATE**
    - **DATA_OPERATOR**: operator image
    **Default Value**: N/A
  --data_source_id
    optional    string    body    **Definition**: Data source ID of a dataset.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --dataset_file_formats.[N]
    optional    array<string>    body    **Definition**: Dataset storage format, for example, JSONL, TXT, MOBI, EPUB, DOCX, or PDF.
    **Constraints**: The value can contain 0 to 40 characters.
  --dataset_schema_format
    optional    string    body    **Definition**: Dataset logic specification, for example, Pangu format.
    **Constraints**: The value can contain 1 to 40 characters.
    **Range**: N/A
    **Default Value**: N/A
  --dataset_sub_type
    optional    string    body    **Definition**: Dataset modal segmentation value, for example, semantic segmentation.
    **Constraints**: The value can contain 1 to 40 characters.
    **Range**: N/A
    **Default Value**: N/A
  --dataset_type
    optional    string    body    **Definition**: Dataset modality category, such as audio, images, or video.
    **Constraints**: The value can contain 1 to 40 characters.
    **Range**: N/A
    **Default Value**: N/A
  --dataset_usage
    optional    string    body    **Definition**: Dataset usage.
    **Constraints**: The value can contain 1 to 40 characters.
    **Range**: N/A
    **Default Value**: N/A
  --import_file_source
    optional    string    body    **Definition**: Source of the file to be imported.
    **Constraints**: This parameter is required when a dataset is imported.
    **Range**
    - **OBS**: Import from OBS.
    - **LOCAL**: Import from a local PC.
    **Default Value**: N/A
  --parent_asset_id
    optional    string    body    **Definition**: Parent asset ID.
    **Constraints**: The value is a string of 1 to 36 characters, including digits.
    **Range**: N/A
    **Default Value**: N/A
  --source_job_id
    optional    string    body    **Definition**: Model source job ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --source_job_name
    optional    string    body    **Definition**: Model source job name.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --source_operation
    optional    string    body    **Definition**: Operation from which the model comes.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --status
    optional    string    body    **Definition**: Asset status.
    **Constraints**: N/A
    **Range**
    - **online**
    - **offline**
    - **waiting**
    **Default Value**: N/A
  --support_actions.[N]
    optional    array<string>    body    **Definition**: List of operations supported by the asset, for example, **SFT** (supervised fine-tuning), **LORA** (LoRA fine-tuning), **ONLINE-DEPLOY** (real-time deployment), and **AgenticRL** (reinforcement learning).
    **Constraints**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreateAsset --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateAsset --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "actions": [
      {
        "action_dir": "string",
        "action_type": "string"
      }
    ],
    "api_version": "string",
    "asset_capabilities": [
      {}
    ],
    "asset_code": "string",
    "asset_desc": "string",
    "asset_group_desc": "string",
    "asset_group_id": "string",
    "asset_location": "string",
    "asset_name": "string",
    "asset_series": "DeepSeek,Qwen,Wan,GPT,Llama,GLM,ERNIE,Mistral,Kimi,Other",
    "asset_source": "Publish",
    "asset_source_type": "preset_train",
    "asset_type": "MODEL",
    "asset_version": "string",
    "data_source_id": "string",
    "dataset_file_formats": [
      {}
    ],
    "dataset_schema_format": "ALPACA",
    "dataset_sub_type": "PLAIN_TXT",
    "dataset_type": "AUDIO",
    "dataset_usage": "GENERAL",
    "import_file_source": "OBS",
    "parent_asset_id": "string",
    "source_job_id": "string",
    "source_job_name": "string",
    "source_operation": "string",
    "status": "online",
    "support_actions": [
      {}
    ]
  },
  "path": {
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
hcloud ModelArts CreateAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  asset_id
    string    **Definition**: Asset ID.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asset_id": "0c2098ebae80d3e22f31c011e23a97cd"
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
