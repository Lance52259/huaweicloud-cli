# UpdateNotificationTemplate

This interface is used to modify a notification template by name.

- Service: LTS (LTS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/{{domain_id}}/lts/events/notification/templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_id
    required    string    path    Account ID. For details, see Obtaining Account IDs, Project IDs, Log Group IDs, and Log Stream IDs.（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
  --locale
    required    string    body    -
  --name
    required    string    body    -
  --source
    required    string    body    -
  --templates.[N].content
    required    string    body    -
  --templates.[N].sub_type
    required    string    body    -
  --desc
    optional    string    body    -
  --templates.[N].topic
    optional    string    body    -
  --type.[N]
    optional    array<string>    body    -
```

## Examples

1. Run `hcloud LTS UpdateNotificationTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS UpdateNotificationTemplate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "desc": "value",
    "locale": "value",
    "name": "value",
    "source": "value",
    "templates": [
      {
        "content": "value",
        "sub_type": "value",
        "topic": "value"
      }
    ],
    "type": [
      {}
    ]
  },
  "path": {
    "domain_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud LTS UpdateNotificationTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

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
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "desc": "string",
  "locale": "string",
  "name": "string",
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
### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.2016",
  "error_msg": "desc is invalid!"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.2016",
  "error_msg": "Failed to update notification template"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
