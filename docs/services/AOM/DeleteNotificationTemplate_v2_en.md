# DeleteNotificationTemplate

This API is used to delete a message template.

- Service: AOM (AOM)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/events/notification/templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID.
    - To delete the message template of an enterprise project, enter the enterprise project ID.
    - If this parameter is not specified, the message template of the default enterprise project is deleted.
  --names.[N]
    required    array<string>    body    List of message templates to be deleted.
```

## Examples

1. Run `hcloud AOM DeleteNotificationTemplate/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM DeleteNotificationTemplate/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "names": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AOM DeleteNotificationTemplate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
