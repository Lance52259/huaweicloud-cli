# ShowNotificationTemplate

This interface is used to query a notification template.

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/{{domain_id}}/lts/events/notification/template/{{template_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_id
    required    string    path    Account ID. For details, see Obtaining Account IDs, Project IDs, Log Group IDs, and Log Stream IDs.（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
  --template_name
    required    string    path    template_name
```

## Examples

```bash
hcloud LTS ShowNotificationTemplate --cli-profile=profileName --project_id=value --domain_id=value --template_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  desc
    string    -
  locale
    string    -
  name
    string    -
  source
    string    -
  templates
    array    -
  templates.content
    string    -
  templates.sendType
    string    -
  templates.sub_type
    string    -
  templates.topic
    string    -
  templates.version
    string    -
  type
    array    -
  create_time
    integer    Creation time, which is a timestamp in milliseconds.
  modify_time
    integer    Update time, which is a millisecond timestamp.
  project_id
    string    Project ID. For details, see Obtaining Account IDs, Project IDs, Log Group IDs, and Log Stream IDs.（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 0,
  "desc": "string",
  "locale": "string",
  "modify_time": 0,
  "name": "string",
  "project_id": "string",
  "source": "string",
  "templates": [
    {
      "content": "string",
      "sendType": "string",
      "sub_type": "string",
      "topic": "string",
      "version": "string"
    }
  ],
  "type": [
    "string"
  ]
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.2018",
  "error_msg": "Failed to get notification template."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
