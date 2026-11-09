# InitializeStandardTemplate

Initialize the data standard template.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/design/standards/templates/action`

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
  --action-id
    required    string    query    If action-id is set to init, this parameter is a fixed parameter for initializing the data standard template.
  --fields.[N].actived
    optional    boolean    body    Indicates whether to display the default item. The default item is displayed and cannot be modified. The value true indicates that the attribute is displayed when the data standard is used (the attribute can be operated during adding, modification, and query). The value false indicates that the attribute is not displayed when the data standard is used.
  --fields.[N].create_by
    optional    string    body    Creator.
  --fields.[N].create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --fields.[N].description
    optional    string    body    Attribute description.
  --fields.[N].descriptionEn
    optional    string    body    Attribute description in English.
  --fields.[N].disabled
    optional    boolean    body    Disable or not.
  --fields.[N].displayed_name
    optional    string    body    Frontend display name.
  --fields.[N].displayed_name_en
    optional    string    body    Frontend display name in English.
  --fields.[N].fd_name
    optional    string    body    Attribute name.
  --fields.[N].fd_name_en
    optional    string    body    English name of an attribute.
  --fields.[N].field_type
    optional    integer    body    Field type. The value 0 indicates a system field, and the value 1 indicates a customized field.
  --fields.[N].id
    optional    string    body    Data standard ID, which is a string
  --fields.[N].label
    optional    string    body    Attribute tag.
  --fields.[N].optional_values
    optional    string    body    Allowed value.
  --fields.[N].required
    optional    boolean    body    Whether the header input parameter is mandatory. true: mandatory; false: optional.
  --fields.[N].searchable
    optional    boolean    body    Indicates whether the content can be searched. The value true indicates that the data can be searched on the data standard list page, and the value false indicates that the data cannot be searched on the data standard list page.
  --fields.[N].update_by
    optional    string    body    Person who updates the information.
  --fields.[N].update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio InitializeStandardTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio InitializeStandardTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "fields": [
      {
        "actived": true,
        "create_by": "string",
        "create_time": "string",
        "description": "string",
        "descriptionEn": "string",
        "disabled": true,
        "displayed_name": "string",
        "displayed_name_en": "string",
        "fd_name": "string",
        "fd_name_en": "string",
        "field_type": 0,
        "id": "string",
        "label": "string",
        "optional_values": "string",
        "required": true,
        "searchable": true,
        "update_by": "string",
        "update_time": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "action-id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio InitializeStandardTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.[N].fd_name
    string    Attribute name.
  data.value.[N].fd_name_en
    string    English name of an attribute.
  data.value.[N].description
    string    Attribute description.
  data.value.[N].descriptionEn
    string    Attribute description in English.
  data.value.[N].label
    string    Attribute tag.
  data.value.[N].disabled
    boolean    Disable or not.
  data.value.[N].id
    string    Data standard ID, which is a string
  data.value.[N].actived
    boolean    Indicates whether to display the default item. The default item is displayed and cannot be modified. The value true indicates that the attribute is displayed when the data standard is used (the attribute can be operated during adding, modification, and query). The value false indicates that the attribute is not displayed when the data standard is used.
  data.value.[N].required
    boolean    Whether the header input parameter is mandatory. true: mandatory; false: optional.
  data.value.[N].searchable
    boolean    Indicates whether the content can be searched. The value true indicates that the data can be searched on the data standard list page, and the value false indicates that the data cannot be searched on the data standard list page.
  data.value.[N].optional_values
    string    Allowed value.
  data.value.[N].field_type
    integer    Field type. The value 0 indicates a system field, and the value 1 indicates a customized field.
  data.value.[N].displayed_name
    string    Frontend display name.
  data.value.[N].displayed_name_en
    string    Frontend display name in English.
  data.value.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.[N].create_by
    string    Creator.
  data.value.[N].update_by
    string    Person who updates the information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": [
      {
        "actived": true,
        "description": "Data Type",
        "displayed_name": "Data type",
        "displayed_name_en": "Data type",
        "fd_name": "dataType",
        "id": "793889740775657472",
        "required": true,
        "searchable": true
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
### Error response example (HTTP 404)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
