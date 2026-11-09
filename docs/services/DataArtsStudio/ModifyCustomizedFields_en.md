# ModifyCustomizedFields

Modify customized items (including table customized items, attribute customized items, theme customized items, and service indicator customized items).

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/design/customized-fields`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --type
    required    string    body    Type of a customized item.
    Options:
    - TABLE: table customized item
    - ATTRIBUTE: customized attribute item
    - SUBJECT: theme customization item
    - METRIC: service indicator customization item
  --fields.[N].create_by
    optional    string    body    Creator, which is read-only.
  --fields.[N].create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --fields.[N].description
    optional    string    body    Description of a user-defined item.
  --fields.[N].id
    optional    string    body    ID, which is a string
  --fields.[N].name_ch
    optional    string    body    Chinese name of a user-defined item.
  --fields.[N].name_en
    optional    string    body    English name of a customized item.
  --fields.[N].not_null
    optional    boolean    body    Whether a parameter is mandatory.
  --fields.[N].optional_values
    optional    string    body    Sorting order. Options: If there are multiple optional values, separate them with semicolons (;).
  --fields.[N].ordinal
    optional    integer    body    System sorting field. You do not need to set this parameter when creating or modifying a record.
  --fields.[N].type
    optional    string    body    Type of a customized item.
    Options:
    - TABLE: table customized item
    - ATTRIBUTE: customized attribute item
    - SUBJECT: theme customization item
    - METRIC: service indicator customization item
  --fields.[N].update_by
    optional    string    body    Updater, which is read-only.
  --fields.[N].update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ModifyCustomizedFields --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ModifyCustomizedFields --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "fields": [
      {
        "create_by": "string",
        "create_time": "string",
        "description": "string",
        "id": "string",
        "name_ch": "string",
        "name_en": "string",
        "not_null": true,
        "optional_values": "string",
        "ordinal": 0,
        "type": "TABLE",
        "update_by": "string",
        "update_time": "string"
      }
    ],
    "type": "TABLE"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ModifyCustomizedFields --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.[N].id
    string    ID, which is a string
  data.value.[N].name_ch
    string    Chinese name of a user-defined item.
  data.value.[N].name_en
    string    English name of a customized item.
  data.value.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.[N].optional_values
    string    Sorting order. Options: If there are multiple optional values, separate them with semicolons (;).
  data.value.[N].type
    string    Type of a customized item.
    Options:
    - TABLE: table customized item
    - ATTRIBUTE: customized attribute item
    - SUBJECT: theme customization item
    - METRIC: service indicator customization item
  data.value.[N].ordinal
    integer    System sorting field. You do not need to set this parameter when creating or modifying a record.
  data.value.[N].description
    string    Description of a user-defined item.
  data.value.[N].create_by
    string    Creator, which is read-only.
  data.value.[N].update_by
    string    Updater, which is read-only.
  data.value.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": [
      {
        "create_by": "string",
        "create_time": "string",
        "description": "string",
        "id": "string",
        "name_ch": "string",
        "name_en": "string",
        "not_null": true,
        "optional_values": "string",
        "ordinal": 0,
        "type": "TABLE",
        "update_by": "string",
        "update_time": "string"
      }
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
