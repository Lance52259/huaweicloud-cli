# UpdateNotificationTemplate

This API is used to modify a message template.

- Service: AOM (AOM)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/events/notification/templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. For details, see [Obtaining an Enterprise Project ID](aom_04_0024.xml).
    - To modify the message template of an enterprise project, enter the enterprise project ID.
    - If this parameter is not specified, the message template of the default enterprise project is modified.
  --locale
    required    string    body    Message template language.
  --name
    required    string    body    Message template name, which cannot be modified.
  --templates
    required    string    body    Message template content.
    The content is escaped from JSON arrays consisting of the following parameters:
    
    |Name|Mandatory|Parameter Type|Description|
    |--|--|--|--|
    |content|Yes|String|Message template content. | 
    |subType|Yes|String|Notification mode. Options: email, SMS, and webhook. |
    |topic|No|String|Email subject. |
    |sendType|No|String|Message template format, which must be specified if **subType** is set to **webhook**. Options: HTML and JSON.  |
    |version |Yes|String| The default value is **v2**. |
  --desc
    optional    string    body    Message template description.
```

## Examples

1. Run `hcloud AOM UpdateNotificationTemplate/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM UpdateNotificationTemplate/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "desc": "value",
    "locale": "value",
    "name": "value",
    "templates": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AOM UpdateNotificationTemplate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
