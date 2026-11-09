# UpdateStorageMode

Changes the OBS storage class of a media asset.

By default, the **Standard** storage class applies to media asset upload. You can change the storage class to **Infrequent Access** or **Archive**.
- **Infrequent Access** can be restored to **Standard** or downgraded to **Archive**.
- **Archive** can only be restored to **Standard** and cannot be directly changed to **Infrequent Access**.

The minimum storage period of **Infrequent Access** is 30 days, and that of **Archive** is 90 days. If media assets are retrieved or deleted before the storage period expires, you will still be charged based on the minimum storage period. You will be charged for media asset retrieval when restoring the storage class from **Infrequent Access** or **Archive** to **Standard**.

- Service: VOD (VOD)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/asset/storage-mode`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --asset_id
    required    string    body    Original media asset ID.
  --storage_mode
    required    string    body    Storage mode.
    
    Options:
    - **STANDARD**: OBS Standard
    - **WARM**: Infrequent Access
    - **COLD**: Archive
  --days
    optional    integer    body    Time when the storage class is temporarily changed from **Archive** to **Standard**.
  --restore_mode
    optional    string    body    How the storage class is changed from **Archive** to another option.
    
    Options:
    - **TEMP**: temporarily
    - **FOREVER**: permanently
  --restore_tier
    optional    string    body    Archive restoration options:
    - **EXPEDITED**: quick restoration
    - **STANDARD**: standard restoration
    
    Default value: **EXPEDITED**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD UpdateStorageMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD UpdateStorageMode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "asset_id": "string",
    "days": 0,
    "restore_mode": "TEMP",
    "restore_tier": "EXPEDITED",
    "storage_mode": "STANDARD"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD UpdateStorageMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_result_array.[N].asset_id
    string    Media asset ID.
  task_result_array.[N].status
    string    Checks whether the task for changing the media asset storage mode is successfully delivered. Options:
    - **SUCCEED**
    - **FAILED**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_result_array": [
    {
      "asset_id": "2305739f855413a84af9e6ad6e2b21be",
      "status": "SUCCEED"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
