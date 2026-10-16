# ShowRecordCallbackConfig

This API is used to query details about a recording callback.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/record/callbacks/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    Recording callback ID.
```

## Examples

```bash
hcloud Live ShowRecordCallbackConfig/v1 --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
{
  "app": "*",
  "create_time": "2020-03-02T08:59:45Z",
  "id": "e2fe84def7e476651034ec4b9e92bc30",
  "notify_callback_url": "http://100.95.129.234:8456/base_record_notify",
  "notify_event_subscription": [
    "RECORD_FILE_COMPLETE",
    "RECORD_NEW_FILE_START"
  ],
  "publish_domain": "publish.xxx.com",
  "update_time": "2020-03-09T08:59:45Z"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
