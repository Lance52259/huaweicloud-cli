# ListNotificationTemplates

This interface is used to query notification templates.

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/{{domain_id}}/lts/events/notification/templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_id
    required    string    path    Account ID. For details, see Obtaining Account IDs, Project IDs, Log Group IDs, and Log Stream IDs.（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
  --limit
    optional    integer    query    Data volume per page. The maximum value is 100.
  --offset
    optional    integer    query    Queries the cursor. The initial value is 0. The value is obtained from the previous return value.
```

## Examples

```bash
hcloud LTS ListNotificationTemplates --cli-profile=profileName --project_id=value --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  results
    array    Template Array
  results.desc
    string    -
  results.locale
    string    -
  results.name
    string    -
  results.source
    string    -
  results.templates
    array    -
  results.templates.content
    string    -
  results.templates.sendType
    string    -
  results.templates.sub_type
    string    -
  results.templates.topic
    string    -
  results.templates.version
    string    -
  results.type
    array    -
  results.create_time
    integer    Creation time, which is a timestamp in milliseconds.
  results.modify_time
    integer    Update time, which is a millisecond timestamp.
  results.project_id
    string    Project ID. For details, see Obtaining Account IDs, Project IDs, Log Group IDs, and Log Stream IDs.（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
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
  ]
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.2017",
  "error_msg": "Find Alarm rule failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
