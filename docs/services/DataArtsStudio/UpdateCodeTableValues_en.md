# UpdateCodeTableValues

Edit the values of the fields in the lookup table.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/design/code-tables/{{id}}/values`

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
  --id
    required    string    path    Entity ID, which is a string
  --to_add.[N].code_table_field_values.[N].description
    optional    string    body    Description.
  --to_add.[N].code_table_field_values.[N].fd_id
    optional    string    body    Attribute ID of the lookup table, which is a string
  --to_add.[N].code_table_field_values.[N].fd_value
    optional    string    body    Code list attribute value.
  --to_add.[N].code_table_field_values.[N].id
    optional    string    body    Lookup table field ID, which is a string
  --to_add.[N].code_table_field_values.[N].ordinal
    optional    integer    body    Sequence number.
  --to_add.[N].code_table_id
    optional    string    body    ID of the lookup table (mandatory for update), which is a string
  --to_add.[N].count_field_values
    optional    integer    body    Total number of lookup table attribute values.
  --to_add.[N].data_type
    optional    string    body    Field type
  --to_add.[N].data_type_extend
    optional    string    body    Extended field of the data type.
  --to_add.[N].description
    optional    string    body    Description.
  --to_add.[N].domain_type
    optional    string    body    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  --to_add.[N].id
    optional    string    body    Lookup table field ID, which is a string
  --to_add.[N].is_unique_key
    optional    boolean    body    Whether the field is unique.
  --to_add.[N].name_ch
    optional    string    body    Field name, in Chinese.
  --to_add.[N].name_en
    optional    string    body    Field name, in English.
  --to_add.[N].ordinal
    optional    integer    body    Sequence number.
  --to_modify.[N].code_table_field_values.[N].description
    optional    string    body    Description.
  --to_modify.[N].code_table_field_values.[N].fd_id
    optional    string    body    Attribute ID of the lookup table, which is a string
  --to_modify.[N].code_table_field_values.[N].fd_value
    optional    string    body    Code list attribute value.
  --to_modify.[N].code_table_field_values.[N].id
    optional    string    body    Lookup table field ID, which is a string
  --to_modify.[N].code_table_field_values.[N].ordinal
    optional    integer    body    Sequence number.
  --to_modify.[N].code_table_id
    optional    string    body    ID of the lookup table (mandatory for update), which is a string
  --to_modify.[N].count_field_values
    optional    integer    body    Total number of lookup table attribute values.
  --to_modify.[N].data_type
    optional    string    body    Field type
  --to_modify.[N].data_type_extend
    optional    string    body    Extended field of the data type.
  --to_modify.[N].description
    optional    string    body    Description.
  --to_modify.[N].domain_type
    optional    string    body    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  --to_modify.[N].id
    optional    string    body    Lookup table field ID, which is a string
  --to_modify.[N].is_unique_key
    optional    boolean    body    Whether the field is unique.
  --to_modify.[N].name_ch
    optional    string    body    Field name, in Chinese.
  --to_modify.[N].name_en
    optional    string    body    Field name, in English.
  --to_modify.[N].ordinal
    optional    integer    body    Sequence number.
  --to_remove.[N].code_table_field_values.[N].description
    optional    string    body    Description.
  --to_remove.[N].code_table_field_values.[N].fd_id
    optional    string    body    Attribute ID of the lookup table, which is a string
  --to_remove.[N].code_table_field_values.[N].fd_value
    optional    string    body    Code list attribute value.
  --to_remove.[N].code_table_field_values.[N].id
    optional    string    body    Lookup table field ID, which is a string
  --to_remove.[N].code_table_field_values.[N].ordinal
    optional    integer    body    Sequence number.
  --to_remove.[N].code_table_id
    optional    string    body    ID of the lookup table (mandatory for update), which is a string
  --to_remove.[N].count_field_values
    optional    integer    body    Total number of lookup table attribute values.
  --to_remove.[N].data_type
    optional    string    body    Field type
  --to_remove.[N].data_type_extend
    optional    string    body    Extended field of the data type.
  --to_remove.[N].description
    optional    string    body    Description.
  --to_remove.[N].domain_type
    optional    string    body    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  --to_remove.[N].id
    optional    string    body    Lookup table field ID, which is a string
  --to_remove.[N].is_unique_key
    optional    boolean    body    Whether the field is unique.
  --to_remove.[N].name_ch
    optional    string    body    Field name, in Chinese.
  --to_remove.[N].name_en
    optional    string    body    Field name, in English.
  --to_remove.[N].ordinal
    optional    integer    body    Sequence number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio UpdateCodeTableValues --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio UpdateCodeTableValues --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "to_add": [
      {
        "code_table_field_values": [
          {
            "description": "string",
            "fd_id": "string",
            "fd_value": "string",
            "id": "string",
            "ordinal": 0
          }
        ],
        "code_table_id": "string",
        "count_field_values": 0,
        "data_type": "string",
        "data_type_extend": "string",
        "description": "string",
        "domain_type": "NUMBER",
        "id": "string",
        "is_unique_key": true,
        "name_ch": "string",
        "name_en": "string",
        "ordinal": 0
      }
    ],
    "to_modify": [
      {
        "code_table_field_values": [
          {
            "description": "string",
            "fd_id": "string",
            "fd_value": "string",
            "id": "string",
            "ordinal": 0
          }
        ],
        "code_table_id": "string",
        "count_field_values": 0,
        "data_type": "string",
        "data_type_extend": "string",
        "description": "string",
        "domain_type": "NUMBER",
        "id": "string",
        "is_unique_key": true,
        "name_ch": "string",
        "name_en": "string",
        "ordinal": 0
      }
    ],
    "to_remove": [
      {
        "code_table_field_values": [
          {
            "description": "string",
            "fd_id": "string",
            "fd_value": "string",
            "id": "string",
            "ordinal": 0
          }
        ],
        "code_table_id": "string",
        "count_field_values": 0,
        "data_type": "string",
        "data_type_extend": "string",
        "description": "string",
        "domain_type": "NUMBER",
        "id": "string",
        "is_unique_key": true,
        "name_ch": "string",
        "name_en": "string",
        "ordinal": 0
      }
    ]
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio UpdateCodeTableValues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.[N].id
    string    Lookup table field ID, which is a string
  data.value.[N].code_table_id
    string    ID of the lookup table (mandatory for update), which is a string
  data.value.[N].ordinal
    integer    Sequence number.
  data.value.[N].name_en
    string    Field name, in English.
  data.value.[N].name_ch
    string    Field name, in Chinese.
  data.value.[N].description
    string    Description.
  data.value.[N].data_type
    string    Field type
  data.value.[N].domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.[N].data_type_extend
    string    Extended field of the data type.
  data.value.[N].is_unique_key
    boolean    Whether the field is unique.
  data.value.[N].code_table_field_values.[N].id
    string    Lookup table field ID, which is a string
  data.value.[N].code_table_field_values.[N].fd_id
    string    Attribute ID of the lookup table, which is a string
  data.value.[N].code_table_field_values.[N].fd_value
    string    Code list attribute value.
  data.value.[N].code_table_field_values.[N].ordinal
    integer    Sequence number.
  data.value.[N].code_table_field_values.[N].description
    string    Description.
  data.value.[N].count_field_values
    integer    Total number of lookup table attribute values.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": [
      {
        "code_table_field_values": [
          {
            "description": null,
            "fd_id": "77534",
            "fd_value": "taxi",
            "id": "14829936",
            "ordinal": 1
          }
        ],
        "code_table_id": "string",
        "count_field_values": 0,
        "data_type": "string",
        "data_type_extend": "string",
        "description": "string",
        "domain_type": "NUMBER",
        "id": "string",
        "is_unique_key": true,
        "name_ch": "string",
        "name_en": "string",
        "ordinal": 0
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
