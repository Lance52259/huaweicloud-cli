# ListIssueCustomFields

Queries the optional list of customized fields of the Scrum work item. All fields that meet the custom_fields or names condition are returned. If neither of the two values is transferred, the list of all customized fields is returned.

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `POST /v4/projects/{{project_id}}/issues/custom-fields`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --custom_fields.[N]
    optional    array<string>    body    Custom Parameter
  --included_not_in_use
    optional    boolean    body    Indicates whether the result includes the custom fields not in use. By default, only the custom fields in use are queried. Set 'included_not_in_use' to true, the result will contain all custom fields in the project.
  --names.[N]
    optional    array<string>    body    Meanings displayed on the customized field page
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ProjectMan ListIssueCustomFields --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan ListIssueCustomFields --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "custom_fields": [
      {}
    ],
    "included_not_in_use": true,
    "names": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ProjectMan ListIssueCustomFields --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  datas.[N].name
    string    Custom Parameter
  datas.[N].custom_field
    string    Custom Parameter
  datas.[N].options
    string    Optional values of a customized field. Use commas (,) to separate multiple values.
  datas.[N].type
    string    User-defined field type,
    textArea: multi-line text, which can contain only Chinese characters, uppercase letters, lowercase letters, digits, underscores (_), and hyphens (-) and cannot exceed 500 characters.
    text: single-line text, which can contain only Chinese characters, uppercase letters, lowercase letters, digits, underscores (_), and hyphens (-) and cannot exceed 500 characters.
    The select drop-down list box can contain only Chinese characters, uppercase letters, lowercase letters, digits, underscores (_), and hyphens (-). Each option can contain a maximum of 40 characters. A maximum of 60 options can be defined.
    number: The value range is set when a user creates a customized field.
    The value of date is accurate to year, month, and day, and the value of time_date is accurate to hour, minute, and second. The value is a long integer timestamp.
    The check box can contain only Chinese characters, uppercase letters, lowercase letters, digits, underscores (_), and hyphens (-). Each option can contain a maximum of 40 characters. A maximum of 60 options can be defined.
    The radio option button can contain only Chinese characters, uppercase letters, lowercase letters, digits, underscores (_), and hyphens (-). Each option can contain a maximum of 40 characters. A maximum of 60 options can be defined.
  datas.[N].tracker_ids.[N]
    array<integer>    Work item types supported by user-defined fields: 2 task/task, 3 defect /Bug,5Epic,6Feature,7Story
  datas.[N].create_time
    string    Created time of a custom field
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datas": [
    {
      "create_time": "string",
      "custom_field": "custom_field16",
      "name": "Drop-down list box",
      "options": "Drop-down option 1, drop-down option 2",
      "tracker_ids": [
        7
      ],
      "type": "ratio"
    }
  ]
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
