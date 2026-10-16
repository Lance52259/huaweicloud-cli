# CreateCustomfields

Creating a Customized Field for a Work Item Type

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `POST /v3/{{project_id}}/custom-fields`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --memo
    required    string    body    Description
  --name
    required    string    body    Parameter
  --options
    required    string    body    Options
  --scrum_type
    required    string    body    Type
  --type
    required    string    body    Customized Field Type Optional Type textArea|select|radio|text|checkbox|date|time_date|number
```

## Examples

1. Run `hcloud ProjectMan CreateCustomfields --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan CreateCustomfields --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "memo": "value",
    "name": "value",
    "options": "value",
    "scrum_type": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan CreateCustomfields --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  options
    string    Options
  region
    string    System fields
  id
    integer    Field ID.
  identifier
    string    Field ID.
  project_id
    integer    Project ID
  tracker_id
    integer    Work item type ID. The options are as follows: 2: task; 3: defect /Bug,5Epic,6Feature,7Story
  custom_field
    string    System Field Name
  type
    string    Field Type
  name
    string    Parameter
  sort
    integer    System fields
  memo
    string    Description
  created
    string    Created
  modified
    string    Time when the gateway response was last modified
  is_delete
    boolean    Deleted or Not
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created": "2020-06-02T10:45:09Z",
  "custom_field": "custom_field34",
  "id": 1,
  "identifier": "81abca040032407bb62d52536d69ce2d",
  "is_delete": false,
  "memo": "Description",
  "modified": 1,
  "name": "test",
  "options": "Drop-down option 1, drop-down option 2",
  "project_id": 2282492,
  "region": "southchina",
  "sort": 1,
  "tracker_id": 3,
  "type": "select"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
