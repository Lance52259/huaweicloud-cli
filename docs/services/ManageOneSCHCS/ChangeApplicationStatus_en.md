# ChangeApplicationStatus

Changing the Application Status.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/application/v5.0/applications/{{id}}/change-status`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ChangeApplicationStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ChangeApplicationStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ChangeApplicationStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
