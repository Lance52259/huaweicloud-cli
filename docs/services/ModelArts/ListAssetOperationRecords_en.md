# ListAssetOperationRecords

This API is used to query asset operation records in pagination mode on ModelArts.
It is used when you need to retrieve and audit the operation history of assets. You can use this API to query operation records by multiple criteria and display them on multiple pages. Before using this API, ensure that you have the access permission. If you do not have the required permissions, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/assets/operation-records`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --asset_code
    optional    string    query    **Definition**: Asset code.
    **Constraints**: The value can contain 1 to 64 characters.
    **Range**: N/A
    **Default Value**: N/A
  --asset_id
    optional    string    query    **Definition**: Asset ID.
    **Constraints**: The value can contain 1 to 64 characters.
    **Range**: N/A
    **Default Value**: N/A
  --is_deleted
    optional    boolean    query    **Definition**: Whether the task is deleted.
    **Constraints**: N/A
    **Range**: **true** or **false**
    **Default Value**: N/A
  --job_id
    optional    string    query    **Definition**: Associated task ID.
    **Constraints**: The value can contain 1 to 64 characters.
    **Range**: N/A
    **Default Value**: N/A
  --job_name
    optional    string    query    **Definition**: Associated task name.
    **Constraints**: The value can contain 1 to 128 characters.
    **Range**: N/A
    **Default Value**: N/A
  --job_status
    optional    string    query    **Definition**: Associated task status.
    **Constraints**: The value can contain 1 to 40 characters.
    **Range**: N/A
    **Default Value**: N/A
  --job_type
    optional    string    query    **Definition**: Job type.
    **Constraints**: The value can contain 1 to 40 characters.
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
  --record_id
    optional    string    query    **Definition**: Operation record ID.
    **Constraints**: The value can contain 1 to 64 characters.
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
  --user_id
    optional    string    query    **Definition**: Operation user ID.
    **Constraints**: The value can contain 1 to 36 characters.
    **Range**: N/A
    **Default Value**: N/A
  --user_name
    optional    string    query    **Definition**: Operation username.
    **Constraints**: The value can contain 1 to 128 characters.
    **Range**: N/A
    **Default Value**: N/A
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListAssetOperationRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListAssetOperationRecords --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_code": "value",
    "asset_id": "value",
    "is_deleted": true,
    "job_id": "value",
    "job_name": "value",
    "job_status": "value",
    "job_type": "value",
    "limit": 1,
    "offset": 1,
    "record_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "user_id": "value",
    "user_name": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListAssetOperationRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Definition**: Total number of operation records.
  data.[N].record_id
    string    **Definition**: Operation record ID.
    **Range**: N/A
  data.[N].project_id
    string    **Definition**: Huawei Cloud project ID. To obtain a project ID, go to the ModelArts Studio console, press **F12** to access the developer tool, refresh the page, find the /rest/me API in the **Network** tab, and then locate the **project_id** field in the response of the API.
    **Range**: N/A
  data.[N].workspace_id
    string    **Definition**: Workspace ID. To obtain the value, click the target project name on the platform, and check the project settings page. If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
    **Range**: N/A
  data.[N].job_type
    string    **Definition**: Job type.
    **Range**
    - **PRETRAIN**: pre-training
    - **SFT**: full fine-tuning
    - **RFT**: reinforcement fine-tuning
    - **RLHF**: reinforcement learning
    - **QUANTIZATION**
    - **MANUAL-EVALUATION**
    - **AUTO-EVALUATION**
    - **ONLINE-DEPLOY**: real-time deployment
    - **EDGE-DEPLOY**
    - **LORA**: LoRA fine-tuning
    - **QLORA**: QLoRA fine-tuning
    - **DATA-CLEANING**
    - **DATA-IMPORT**
    - **DATA-ANNOTATION**
  data.[N].job_id
    string    **Definition**: Associated task ID.
    **Range**: N/A
  data.[N].job_name
    string    **Definition**: Associated task name.
    **Range**: N/A
  data.[N].job_status
    string    **Definition**: Associated task status.
    **Range**
    - **INIT**: The task is being initialized.
    - **RUNNING**
    - **STOPPED**
    - **FAILED**
    - **SUCCEED**
    - **DELETED**
  data.[N].user_id
    string    **Definition**: Operation user ID.
    **Range**: N/A
  data.[N].user_name
    string    **Definition**: Operation username.
    **Range**: N/A
  data.[N].asset_id
    string    **Definition**: Asset ID.
    **Range**: N/A
  data.[N].service
    string    **Definition**: Source service.
    **Range**: N/A
  data.[N].asset_code
    string    **Definition**: Asset code.
    **Range**: N/A
  data.[N].asset_name
    string    **Definition**: Asset name. Only letters, digits, hyphens (-), underscores (_), periods (.), and spaces are allowed.
    **Range**: N/A
  data.[N].asset_version
    string    **Definition**: Asset version.
    **Range**: N/A
  data.[N].created_at
    string    **Definition**: Time when an operation record was created.
  data.[N].updated_at
    string    **Definition**: Time when an operation record was updated.
  data.[N].is_deleted
    boolean    **Definition**: Whether a task has been deleted. **true**: deleted; **false**: not deleted.
    **Range**: N/A
  data.[N].details
    string    **Definition**: Service operation details.
    **Range**: N/A
  data.[N].record_extend_message
    string    **Definition**: Reserved extended information.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n    \"total_count\": 123,\n    \"data\": [\n        {\n          \"record_id\": 123,\n          \"project_id\": 645557852222222222222222222,\n          \"workspace_id\": 0,\n          \"job_type\": \"SFT\",\n          \"job_id\": 123,\n          \"job_name\": \"test\",\n          \"job_status\": \"INIT\",\n          \"user_name\": \"test\",\n          \"asset_id\": 123,\n          \"service\": \"Dateset\",\n          \"asset_code\": 123,\n          \"asset_name\": \"test\",\n          \"asset_version\": 1,\n          \"created_at\": \"2022-11-09 16:37:24\",\n          \"updated_at\": \"2022-11-09 16:37:24\",\n          \"is_deleted\": false,\n          \"details\": \"xxx\",\n          \"record_extend_message\": \"xxx\"\n        }\n    ]\n}"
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
