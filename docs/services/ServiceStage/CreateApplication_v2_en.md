# CreateApplication

An application is a service system with complete functions and consists of one or more components related to features. This API is used to create an application.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `POST /v2/{{project_id}}/cas/applications`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    Application name.
  --description
    optional    string    body    Application description.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. The default value is 0.
```

## Examples

```bash
hcloud ServiceStage CreateApplication/v2 --cli-profile=profileName --project_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_time
    integer    Creation time.
  creator
    string    Creator.
  description
    string    App description.
  enterprise_project_id
    string    Enterprise project ID.
  id
    string    Application ID.
  name
    string    Application name.
  project_id
    string    Project ID.
  unified_model
    string    Whether to enable the unified model.
  update_time
    integer    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1571110516233,
  "creator": "demo_user",
  "description": "application_description",
  "enterprise_project_id": "0",
  "id": "14356608-381b-4700-9b2b-0a2f115fd5b7",
  "name": "application_name",
  "project_id": "4c5fac143bc3459fae56789ead33a78a",
  "unified_model": null,
  "update_time": 1571110516233
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
