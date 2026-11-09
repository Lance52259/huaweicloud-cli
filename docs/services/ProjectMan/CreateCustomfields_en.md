# CreateCustomfields

Creating a Customized Field for a Work Item Type

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `POST /v3/{{project_id}}/custom-fields`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ProjectMan CreateCustomfields --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan CreateCustomfields --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "memo": "Description 1",
    "name": "Name 1",
    "options": "Drop-down option 1, drop-down option 2",
    "scrum_type": "Bug",
    "type": "select"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ProjectMan CreateCustomfields --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
