# CreateApplication

Create Application.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/application/v3.0/applications`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --name
    required    string    body    Application name(length is from 1 to 64).
  --project_id
    required    string    body    Application resource space id.Support resetting with comma when multiple and 50 projects in maximum.
  --attachment_id
    optional    string    body    application attachment id(Discarded).
  --attachment_name
    optional    string    body    name of application attachment(Discarded).
  --attachment_size
    optional    string    body    size of application attachment(Discarded).
  --description
    optional    string    body    Application description(length is from 0 to 256).
  --enterprise_id
    optional    string    body    quota unit id of the application.Support resetting with comma when multiple and 50 enterprises in maximum(Discarded).
  --owner_description.[N]
    optional    array<string>    body    Application owner description, array contains a maximum of 1000 elements(element length is from 0 to 256). Application Owner, Application Owner Phone, Application Owner Email, Application Owner Description These four parameters are associated parameters and must be displayed at the same time.
  --owner_email
    optional    string    body    Email address of the application owner(length is from 0 to 64, need to match email format).
  --owner_name
    optional    string    body    Application owner(length is from 1 to 64).
  --owner_phone
    optional    string    body    Phone number of the application owner(length is from 0 to 32).
  --portal.[N].description
    optional    string    body    description.
  --portal.[N].name
    optional    string    body    name.
  --supporter_description.[N]
    optional    array<string>    body    Application supporter description, array contains a maximum of 1000 elements(element length is from 0 to 256). Application operator, Application operator Phone, Application operator Email, Application operator Description These four parameters are associated parameters and must be displayed at the same time.
  --supporter_email
    optional    string    body    Email address of the application operator(length is from 0 to 64, need to match email format).
  --supporter_name
    optional    string    body    Application operator(length is from 1 to 64).
  --supporter_phone
    optional    string    body    Phone number of the application operator(length is from 0 to 32).
  --type_id
    optional    string    body    Application type ID(length is 32).
  --vdc_id
    optional    string    body    VDC id of the application(length is 32, 803 added, required to select multiple resource space, versions before 803 select the vdc where a single resource space is located by default).
  --version
    optional    string    body    Application version(length is from 0 to 64).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS CreateApplication --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateApplication --skeleton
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
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS CreateApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "81CA72186F4D381289AE53EAFEEACC9C"
}
```

## Common Error Codes

No built-in error code data for this service.
