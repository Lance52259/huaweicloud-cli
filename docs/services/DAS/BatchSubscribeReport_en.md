# BatchSubscribeReport

Batch Subscribe/Unsubscribe

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/batch-inspection/batch-subscribe`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --email_template_id_list.[N]
    required    array<integer>    body    Email Template ID List
  --subscribe
    required    boolean    body    Whether to subscribe (true - subscribe, false - unsubscribe)
```

## Examples

1. Run `hcloud DAS BatchSubscribeReport --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS BatchSubscribeReport --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "email_template_id_list": [
      {}
    ],
    "subscribe": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS BatchSubscribeReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success_email_template_ids.[N]
    array<integer>    List of successful email templates
  failed_email_template_ids.[N]
    array<integer>    List of failed email templates
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "check_result": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
