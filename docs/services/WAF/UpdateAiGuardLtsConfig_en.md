# UpdateAiGuardLtsConfig

Configure or update the LTS log forwarding settings for a tenant, including log group, log stream ID, and switch status.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/aiguard/config/lts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enabled
    optional    boolean    body    Switch status (true: enabled, false: disabled)
  --lts_id_info.lts_access_stream_id
    optional    string    body    LTS log stream ID
  --lts_id_info.lts_group_id
    optional    string    body    LTS log group ID
```

## Examples

```bash
hcloud WAF UpdateAiGuardLtsConfig --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  enabled
    boolean    Switch status (true: enabled, false: disabled)
  lts_id_info.lts_access_stream_id
    string    LTS log stream ID
  lts_id_info.lts_group_id
    string    LTS log group ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enabled": true,
  "lts_id_info": {
    "lts_access_stream_id": "d7b6a5ff-6c53-4cd4-9d57-f20ee875305",
    "lts_group_id": "d7b6a5ff-6c53-4cd4-9d57-f20ee875305"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
