# UpdateRecordCallbackConfig

This API is used to modify a recording callback.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/record/callbacks/{{id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    Recording callback ID, which was returned after the callback was created.
  --app
    required    string    body    Application name. To match any application, set this parameter to a wildcard character (*). Exact application matching is preferred. If no application is matched, all applications will be matched.
  --publish_domain
    required    string    body    Ingest domain name.
  --key
    optional    string    body    Callback key, which is used for authentication. To ensure user data security, you are advised to set this parameter.
  --notify_callback_url
    optional    string    body    Callback URL for sending recording notifications.
  --notify_event_subscription.[N]
    optional    array<string>    body    Type of recording notifications. **RECORD_NEW_FILE_START**: Recording started. **RECORD_FILE_COMPLETE**: Recording file generated. **RECORD_OVER**: Recording completed. **RECORD_FAILED**: Recording failed. The default value is **RECORD_FILE_COMPLETE**.
  --sign_type
    optional    string    body    Encryption type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live UpdateRecordCallbackConfig/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live UpdateRecordCallbackConfig/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app": "string",
    "key": "string",
    "notify_callback_url": "string",
    "notify_event_subscription": [
      {}
    ],
    "publish_domain": "string",
    "sign_type": "MD5"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live UpdateRecordCallbackConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Recording callback ID, which is returned by the server. This parameter does not need to be carried during creation or modification.
  publish_domain
    string    Ingest domain name.
  app
    string    Application name. To match any application, set this parameter to a wildcard character (*). Exact application matching is preferred. If no application is matched, all applications will be matched.
  notify_callback_url
    string    Callback URL for sending recording notifications.
  notify_event_subscription.[N]
    array<string>    Type of recording notifications. **RECORD_NEW_FILE_START**: Recording started. **RECORD_FILE_COMPLETE**: Recording file generated. **RECORD_OVER**: Recording completed. **RECORD_FAILED**: Recording failed. The default value is **RECORD_FILE_COMPLETE**.
  sign_type
    string    Encryption type.
  key
    string    Callback key, which is used for authentication. To ensure user data security, you are advised to set this parameter.
  create_time
    string    Creation time in the format of yyyy-mm-ddThh:mm:ssZ (UTC time).
  update_time
    string    Modification time in the format of yyyy-mm-ddThh:mm:ssZ (UTC time).
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
