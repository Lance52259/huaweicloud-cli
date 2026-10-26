# ModifyApplication

Edit an application.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/application/v3.0/applications/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --id
    required    string    path    Indicates the app id.
  --name
    required    string    body    Application name.
  --project_id
    required    string    body    Application resource space ID.Support resetting with comma when multiple.
  --attachment_id
    optional    string    body    application attachment id(Discarded).
  --attachment_name
    optional    string    body    name of application attachment(Discarded).
  --attachment_size
    optional    string    body    size of application attachment(Discarded).
  --description
    optional    string    body    Application description.
  --enterprise_id
    optional    string    body    quota unit id of the application(Discarded).
  --owner_description.[N]
    optional    array<string>    body    Application owner description(length is from 0 to 256).
  --owner_email
    optional    string    body    Email address of the application owner.
  --owner_name
    optional    string    body    Application owner.
  --owner_phone
    optional    string    body    Phone number of the application owner.
  --portal.[N].description
    optional    string    body    description.
  --portal.[N].name
    optional    string    body    name.
  --supporter_description.[N]
    optional    array<string>    body    Application supporter description(length is from 0 to 256).
  --supporter_email
    optional    string    body    Email address of the application operator.
  --supporter_name
    optional    string    body    Application operator.
  --supporter_phone
    optional    string    body    Phone number of the application operator.
  --type_id
    optional    string    body    Application type ID.
  --vdc_id
    optional    string    body    VDC id of the application(length is 32, 803 added, required to select multiple resource space, versions before 803 select the vdc where a single resource space is located by default).
  --version
    optional    string    body    Application version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ModifyApplication --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyApplication --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "attachment_id": "value",
    "attachment_name": "value",
    "attachment_size": "value",
    "description": "value",
    "enterprise_id": "value",
    "name": "value",
    "owner_description": [
      {}
    ],
    "owner_email": "value",
    "owner_name": "value",
    "owner_phone": "value",
    "portal": [
      {
        "description": "value",
        "name": "value"
      }
    ],
    "project_id": "value",
    "supporter_description": [
      {}
    ],
    "supporter_email": "value",
    "supporter_name": "value",
    "supporter_phone": "value",
    "type_id": "value",
    "vdc_id": "value",
    "version": "value"
  },
  "path": {
    "id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ModifyApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
