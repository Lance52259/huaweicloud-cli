# ChangeApplicationStatus

Changing the Application Status.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/application/v5.0/applications/{{id}}/change-status`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    path    Indicates the app id.
  --application_status
    required    string    body    Application Status. The value range from initialize, running, retired, change, deploy, pre_change, retireing.
  --display_name
    required    string    body    Display Name(length is from 1 to 64).
  --name
    required    string    body    Application name(length is from 1 to 64).
  --description
    optional    string    body    description.
  --enterprise_project_id
    optional    string    body    Enterprise project id.
  --project_id
    optional    string    body    Project id.
```

## Examples

1. Run `hcloud ManageOneSCHCS ChangeApplicationStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ChangeApplicationStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "application_status": "value",
    "description": "value",
    "display_name": "value",
    "enterprise_project_id": "value",
    "name": "value",
    "project_id": "value"
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ChangeApplicationStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
