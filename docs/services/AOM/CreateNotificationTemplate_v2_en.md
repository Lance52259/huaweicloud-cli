# CreateNotificationTemplate

This API is used to add a message template.

- Service: AOM (AOM)
- API Version: v2
- Request: `POST /v2/{{project_id}}/events/notification/templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. For details, see [Obtaining an Enterprise Project ID](aom_04_0024.xml).
    - To add the message template of an enterprise project, enter the enterprise project ID.
    - If this parameter is not specified, the message template of the default enterprise project is added.
  --locale
    required    string    body    Message template language.
  --name
    required    string    body    Message template name.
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
  --source
    optional    string    body    Message template type.
    - Default: metric/event template.
    - LTS: log template.
```

## Examples

1. Run `hcloud AOM CreateNotificationTemplate/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM CreateNotificationTemplate/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "desc": "value",
    "locale": "value",
    "name": "value",
    "source": "value",
    "templates": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AOM CreateNotificationTemplate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
