# ShowStandardTemplate

This API is used to query data standard templates in the current workspace.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/design/standards/templates`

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
  --limit
    optional    integer    query    Number of records to be queried on each page, that is, Y records to be queried. The default value is 50, and the value range is [1,100].
  --offset
    optional    integer    query    Start coordinate of the query, that is, the number of skipped data records. The value can only be 0 or an integer multiple of limit. If the value does not meet the requirement, the value is rounded down. The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowStandardTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowStandardTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowStandardTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.allFields.[N].fd_name
    string    Attribute name.
  data.value.allFields.[N].fd_name_en
    string    English name of an attribute.
  data.value.allFields.[N].description
    string    Attribute description.
  data.value.allFields.[N].descriptionEn
    string    Attribute description in English.
  data.value.allFields.[N].label
    string    Attribute tag.
  data.value.allFields.[N].disabled
    boolean    Disable or not.
  data.value.allFields.[N].id
    string    Data standard ID, which is a string
  data.value.allFields.[N].actived
    boolean    Indicates whether to display the default item. The default item is displayed and cannot be modified. The value true indicates that the attribute is displayed when the data standard is used (the attribute can be operated during adding, modification, and query). The value false indicates that the attribute is not displayed when the data standard is used.
  data.value.allFields.[N].required
    boolean    Whether the header input parameter is mandatory. true: mandatory; false: optional.
  data.value.allFields.[N].searchable
    boolean    Indicates whether the content can be searched. The value true indicates that the data can be searched on the data standard list page, and the value false indicates that the data cannot be searched on the data standard list page.
  data.value.allFields.[N].optional_values
    string    Allowed value.
  data.value.allFields.[N].field_type
    integer    Field type. The value 0 indicates a system field, and the value 1 indicates a customized field.
  data.value.allFields.[N].displayed_name
    string    Frontend display name.
  data.value.allFields.[N].displayed_name_en
    string    Frontend display name in English.
  data.value.allFields.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.allFields.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.allFields.[N].create_by
    string    Creator.
  data.value.allFields.[N].update_by
    string    Person who updates the information.
  data.value.optional.[N].fd_name
    string    Attribute name.
  data.value.optional.[N].fd_name_en
    string    English name of an attribute.
  data.value.optional.[N].description
    string    Attribute description.
  data.value.optional.[N].descriptionEn
    string    Attribute description in English.
  data.value.optional.[N].label
    string    Attribute tag.
  data.value.optional.[N].disabled
    boolean    Disable or not.
  data.value.optional.[N].id
    string    Data standard ID, which is a string
  data.value.optional.[N].actived
    boolean    Indicates whether to display the default item. The default item is displayed and cannot be modified. The value true indicates that the attribute is displayed when the data standard is used (the attribute can be operated during adding, modification, and query). The value false indicates that the attribute is not displayed when the data standard is used.
  data.value.optional.[N].required
    boolean    Whether the header input parameter is mandatory. true: mandatory; false: optional.
  data.value.optional.[N].searchable
    boolean    Indicates whether the content can be searched. The value true indicates that the data can be searched on the data standard list page, and the value false indicates that the data cannot be searched on the data standard list page.
  data.value.optional.[N].optional_values
    string    Allowed value.
  data.value.optional.[N].field_type
    integer    Field type. The value 0 indicates a system field, and the value 1 indicates a customized field.
  data.value.optional.[N].displayed_name
    string    Frontend display name.
  data.value.optional.[N].displayed_name_en
    string    Frontend display name in English.
  data.value.optional.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.optional.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.optional.[N].create_by
    string    Creator.
  data.value.optional.[N].update_by
    string    Person who updates the information.
  data.value.system_default.[N].fd_name
    string    Attribute name.
  data.value.system_default.[N].fd_name_en
    string    English name of an attribute.
  data.value.system_default.[N].description
    string    Attribute description.
  data.value.system_default.[N].descriptionEn
    string    Attribute description in English.
  data.value.system_default.[N].label
    string    Attribute tag.
  data.value.system_default.[N].disabled
    boolean    Disable or not.
  data.value.system_default.[N].id
    string    Data standard ID, which is a string
  data.value.system_default.[N].actived
    boolean    Indicates whether to display the default item. The default item is displayed and cannot be modified. The value true indicates that the attribute is displayed when the data standard is used (the attribute can be operated during adding, modification, and query). The value false indicates that the attribute is not displayed when the data standard is used.
  data.value.system_default.[N].required
    boolean    Whether the header input parameter is mandatory. true: mandatory; false: optional.
  data.value.system_default.[N].searchable
    boolean    Indicates whether the content can be searched. The value true indicates that the data can be searched on the data standard list page, and the value false indicates that the data cannot be searched on the data standard list page.
  data.value.system_default.[N].optional_values
    string    Allowed value.
  data.value.system_default.[N].field_type
    integer    Field type. The value 0 indicates a system field, and the value 1 indicates a customized field.
  data.value.system_default.[N].displayed_name
    string    Frontend display name.
  data.value.system_default.[N].displayed_name_en
    string    Frontend display name in English.
  data.value.system_default.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.system_default.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.system_default.[N].create_by
    string    Creator.
  data.value.system_default.[N].update_by
    string    Person who updates the information.
  data.value.custom.[N].fd_name
    string    Attribute name.
  data.value.custom.[N].fd_name_en
    string    English name of an attribute.
  data.value.custom.[N].description
    string    Attribute description.
  data.value.custom.[N].descriptionEn
    string    Attribute description in English.
  data.value.custom.[N].label
    string    Attribute tag.
  data.value.custom.[N].disabled
    boolean    Disable or not.
  data.value.custom.[N].id
    string    Data standard ID, which is a string
  data.value.custom.[N].actived
    boolean    Indicates whether to display the default item. The default item is displayed and cannot be modified. The value true indicates that the attribute is displayed when the data standard is used (the attribute can be operated during adding, modification, and query). The value false indicates that the attribute is not displayed when the data standard is used.
  data.value.custom.[N].required
    boolean    Whether the header input parameter is mandatory. true: mandatory; false: optional.
  data.value.custom.[N].searchable
    boolean    Indicates whether the content can be searched. The value true indicates that the data can be searched on the data standard list page, and the value false indicates that the data cannot be searched on the data standard list page.
  data.value.custom.[N].optional_values
    string    Allowed value.
  data.value.custom.[N].field_type
    integer    Field type. The value 0 indicates a system field, and the value 1 indicates a customized field.
  data.value.custom.[N].displayed_name
    string    Frontend display name.
  data.value.custom.[N].displayed_name_en
    string    Frontend display name in English.
  data.value.custom.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.custom.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.custom.[N].create_by
    string    Creator.
  data.value.custom.[N].update_by
    string    Person who updates the information.
  data.value.hasTemplate
    boolean    Whether to use the template
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": {
      "allFields": [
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
      ],
      "custom": [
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
      ],
      "hasTemplate": true,
      "optional": [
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
      ],
      "system_default": [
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
