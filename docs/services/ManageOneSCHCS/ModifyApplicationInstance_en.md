# ModifyApplicationInstance

Edit an application V2.0.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/application/v5.0/applications/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --id
    required    string    path    Indicates the app id.
  --architecture
    required    string    body    Application platform(length is 32).
  --display_name
    required    string    body    Application version(length is from 1 to 64).
  --enterprise_project_id
    required    string    body    Home Enterprise Project(length is 36).
  --vdc_id
    required    string    body    VDC id of the application(length is 36, 803 added, required to select multiple resource space, versions before 803 select the vdc where a single resource space is located by default).
  --additional_attributes.[N].description
    optional    string    body    description.
  --additional_attributes.[N].name
    optional    string    body    name.
  --app_member.[N].description
    optional    string    body    description.
  --app_member.[N].email
    optional    string    body    email.
  --app_member.[N].name
    optional    string    body    name.
  --app_member.[N].phone
    optional    string    body    phone.
  --app_member.[N].type
    optional    string    body    type,Owner-INCHARGER,Implemented by-Supporter
  --attachment_info.[N].attachment_id
    optional    string    body    attachment id.
  --attachment_info.[N].name
    optional    string    body    name.
  --attachment_info.[N].size
    optional    string    body    size.
  --description
    optional    string    body    Application description(length is from 0 to 256).
  --environment_group_id
    optional    string    body    Associated Environment Group ID(length is 36).
  --project_id
    optional    string    body    Application resource space id.Support resetting with comma when multiple and 50 projects in maximum.
  --tags.[N].key
    optional    string    body    key.
  --tags.[N].value
    optional    string    body    value.
  --type_id
    optional    string    body    Application type ID(length is 32,After an application type is modified, the component types of all components of the application are left blank).
  --version
    optional    string    body    Application version(length is from 0 to 64).
```

## Examples

1. Run `hcloud ManageOneSCHCS ModifyApplicationInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyApplicationInstance --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "additional_attributes": [
      {
        "description": "value",
        "name": "value"
      }
    ],
    "app_member": [
      {
        "description": "value",
        "email": "value",
        "name": "value",
        "phone": "value",
        "type": "value"
      }
    ],
    "architecture": "value",
    "attachment_info": [
      {
        "attachment_id": "value",
        "name": "value",
        "size": "value"
      }
    ],
    "description": "value",
    "display_name": "value",
    "enterprise_project_id": "value",
    "environment_group_id": "value",
    "project_id": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "type_id": "value",
    "vdc_id": "value",
    "version": "value"
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyApplicationInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
