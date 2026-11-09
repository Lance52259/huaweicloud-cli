# CreateSubject

Creating a topic

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/design/subjects`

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
  --entity.attributes.dataOwner
    required    string    body    Data subject.
  --entity.attributes.dataOwnerList.[N]
    required    array<string>    body    List of data subjects.
  --entity.attributes.description
    required    string    body    Description.
  --entity.attributes.level
    required    string    body    Level to which a theme belongs.
  --entity.attributes.name
    required    string    body    Name.
  --entity.attributes.nameEng
    required    string    body    English name.
  --entity.attributes.path
    required    string    body    Path. Use slashes (/) to separate them, for example, Operation Domain/Cloud Academy/Cloud Academy Training Solution.
  --entity.attributes.qualifiedName
    required    string    body    Asset name.
  --entity.attributes.alias
    optional    string    body    Alias
  --entity.attributes.createBy
    optional    string    body    Creator.
  --entity.attributes.createTime
    optional    string    body    Creation time. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --entity.attributes.l1
    optional    boolean    body    Indicates whether the layer is L1. Subject area group.
  --entity.attributes.l2
    optional    boolean    body    Indicates whether the layer is L2. Subject area.
  --entity.attributes.l3
    optional    boolean    body    Indicates whether the layer is L3. Business object.
  --entity.attributes.ordinal
    optional    integer    body    Sequence number. Topics are sorted in ascending order based on the ID.
  --entity.attributes.owner
    optional    string    body    Owner of the instance.
  --entity.attributes.parent.id
    optional    string    body    Parent node ID.
  --entity.attributes.parentId
    optional    string    body    Parent node ID.
  --entity.attributes.self_defined_fields.[N].fd_name_ch
    optional    string    body    Chinese name of a user-defined item.
  --entity.attributes.self_defined_fields.[N].fd_name_en
    optional    string    body    English name of a customized item.
  --entity.attributes.self_defined_fields.[N].fd_value
    optional    string    body    Attribute value
  --entity.attributes.self_defined_fields.[N].not_null
    optional    boolean    body    Whether a parameter is mandatory.
  --entity.attributes.tenantId
    optional    string    body    Specifies the tenant ID. For details about how to obtain the value, see the path parameter project_id of this API.
  --entity.attributes.updateBy
    optional    string    body    Person who updates the information.
  --entity.attributes.updateTime
    optional    string    body    Update time. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --entity.typeName
    optional    string    body    Type name. Set this parameter to BusinessCatalog (service layer).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio CreateSubject --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateSubject --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "entity": {
      "attributes": {
        "alias": "string",
        "createBy": "string",
        "createTime": "string",
        "dataOwner": "string",
        "dataOwnerList": [
          {}
        ],
        "description": "string",
        "l1": true,
        "l2": true,
        "l3": true,
        "level": "string",
        "name": "string",
        "nameEng": "string",
        "ordinal": 0,
        "owner": "string",
        "parent": {
          "id": "string"
        },
        "parentId": "string",
        "path": "string",
        "qualifiedName": "string",
        "self_defined_fields": [
          {
            "fd_name_ch": "string",
            "fd_name_en": "string",
            "fd_value": "string",
            "not_null": true
          }
        ],
        "tenantId": "string",
        "updateBy": "string",
        "updateTime": "string"
      },
      "typeName": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio CreateSubject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.name_ch
    string    Chinese name
  data.value.name_en
    string    English name.
  data.value.description
    string    Description
  data.value.qualified_name
    string    Object identification.
  data.value.guid
    string    GUID, which is automatically generated.
  data.value.code
    string    Code.
  data.value.alias
    string    Alias
  data.value.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.permission
    integer    -
  data.value.new_biz.id
    string    Field ID, which is a string
  data.value.new_biz.biz_type
    string    Business entity type.
    Options:
    - AGGREGATION_LOGIC_TABLE: summary table
    - ATOMIC_INDEX: atomic metric
    - ATOMIC_METRIC: atomic metric (new)
    - BIZ_CATALOG: process architecture directory
    - BIZ_METRIC: service indicator
    - CODE_TABLE: code table
    - COMMON_CONDITION: general filter
    - COMPOSITE_METRIC: Compound Metric (new)
    - COMPOUND_METRIC: compound metric
    - CONDITION_GROUP: restriction group
    - DEGENERATE_DIMENSION: degenerate dimension
    - DERIVATIVE_INDEX: derivative indicator
    - DERIVED_METRIC: derivative indicator (new)
    - DIMENSION: dimension
    - DIMENSION_ATTRIBUTE: dimension attribute
    - DIMENSION_HIERARCHIES: dimension level
    - DIMENSION_LOGIC_TABLE: dimension table
    - DIMENSION_TABLE_ATTRIBUTE: dimension attribute
    - DIRECTORY: directory
    - FACT_ATTRIBUTE: fact table attribute
    - FACT_DIMENSION: fact table dimension
    - FACT_LOGIC_TABLE: fact table
    - FACT_MEASURE: fact table measurement
    - FUNCTION: function
    - INFO_ARCH: information architecture (used for modifying themes in batches)
    - MODEL: model
    - QUALITY_RULE: quality rule
    - SECRECY_LEVEL: security level
    - STANDARD_ELEMENT: data standard
    - STANDARD_ELEMENT_TEMPLATE: data standard template
    - SUBJECT: theme
    - Dimension attributes of SUMMARY_DIMENSION_ATTRIBUTE: summary tables
    - SUMMARY_INDEX: summary table indicator attribute
    - SUMMARY_TIME: time period attribute of the SDR table
    - TABLE_MODEL: relationship model (logical model/physical model)
    - TABLE_MODEL_ATTRIBUTE: relationship model attribute (logical model/physical model)
    - TABLE_MODEL_LOGIC: logical entity
    - TABLE_TYPE: table type
    - TAG: tag
    - TIME_CONDITION: time restriction
  data.value.new_biz.biz_id
    string    Business ID, which is a string
  data.value.new_biz.biz_info
    string    Business object information.
  data.value.new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.data_owner
    string    Data owner.
  data.value.data_owner_list
    string    Data owner set.
  data.value.data_department
    string    Data domain.
  data.value.path
    string    Path information.
  data.value.level
    integer    Level information.
  data.value.ordinal
    integer    Sequence number.
  data.value.owner
    string    Owner
  data.value.parent_id
    integer    Parent directory ID, which is a string. If no parent directory ID exists, the parent directory is the root directory.
  data.value.swap_order_id
    integer    ID of the target node at the same layer, which is a string
  data.value.id
    string    Subject ID, which is a string
  data.value.qualified_id
    string    Authentication ID, which is automatically generated
  data.value.create_by
    string    Creator
  data.value.update_by
    string    Person who updates the information.
  data.value.create_time
    string    Creation time
  data.value.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.children_num
    integer    Number of subprocesses, excluding subprocesses. This parameter is not transferred from the front end.
  data.value.self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.relations.[N].id
    string    ID, which is a string
  data.value.relations.[N].source_table_id
    string    Source table ID, which is a string
  data.value.relations.[N].target_table_id
    string    Destination table ID, which is a string
  data.value.relations.[N].name
    string    Relationship name.
  data.value.relations.[N].source_table_name
    string    Name of the source table.
  data.value.relations.[N].target_table_name
    string    Name of the destination table.
  data.value.relations.[N].role
    string    Role.
  data.value.relations.[N].tenant_id
    string    Tenant ID.
  data.value.relations.[N].source_type
    string    Relationship type, which is read-only.
    Options:
    - ONE: Each child (parent) logical entity has only one record in the parent (child) logical entity.
    - ZERO_OR_ONE: indicates that each child (parent) logical entity data record corresponds to only one data record in the parent (child) logical entity.
    - ZERO_OR_N: indicates that each child (parent) logical entity data record may correspond to multiple data records in the parent (child) logical entity.
    - ONE_OR_N: Each child (parent) logical entity corresponds to at least one data record in the parent (child) logical entity.
  data.value.relations.[N].target_type
    string    Relationship type, which is read-only.
    Options:
    - ONE: Each child (parent) logical entity has only one record in the parent (child) logical entity.
    - ZERO_OR_ONE: indicates that each child (parent) logical entity data record corresponds to only one data record in the parent (child) logical entity.
    - ZERO_OR_N: indicates that each child (parent) logical entity data record may correspond to multiple data records in the parent (child) logical entity.
    - ONE_OR_N: Each child (parent) logical entity corresponds to at least one data record in the parent (child) logical entity.
  data.value.relations.[N].create_by
    string    Creator.
  data.value.relations.[N].update_by
    string    Person who updates the information.
  data.value.relations.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.relations.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.relations.[N].mappings.[N].id
    string    ID, which is a string
  data.value.relations.[N].mappings.[N].relation_id
    string    Relationship ID, which is a string
  data.value.relations.[N].mappings.[N].source_field_id
    string    Source field ID, which is a string
  data.value.relations.[N].mappings.[N].target_field_id
    string    Destination field ID, which is a string
  data.value.relations.[N].mappings.[N].source_field_name
    string    Name of the source table.
  data.value.relations.[N].mappings.[N].target_field_name
    string    Name of the destination table.
  data.value.relations.[N].mappings.[N].create_by
    string    Creator.
  data.value.relations.[N].mappings.[N].update_by
    string    Person who updates the information.
  data.value.relations.[N].mappings.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.relations.[N].mappings.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": {
      "alias": "string",
      "children": [
        null
      ],
      "children_num": 0,
      "code": "string",
      "create_by": "string",
      "create_time": "string",
      "data_department": "string",
      "data_owner": "string",
      "data_owner_list": "string",
      "description": "string",
      "guid": "string",
      "id": "string",
      "level": 0,
      "name_ch": "string",
      "name_en": "string",
      "new_biz": {
        "biz_id": "string",
        "biz_info": "string",
        "biz_type": "TABLE_MODE",
        "biz_version": 0,
        "create_time": "string",
        "id": "string",
        "status": "PUBLISHED",
        "update_time": "string"
      },
      "ordinal": 0,
      "owner": "string",
      "parent_id": 0,
      "path": "string",
      "permission": 0,
      "qualified_id": "string",
      "qualified_name": "string",
      "relations": [
        {
          "create_by": "string",
          "create_time": "string",
          "id": "string",
          "mappings": [
            {
              "create_by": "string",
              "create_time": "string",
              "id": "string",
              "relation_id": "string",
              "source_field_id": "string",
              "source_field_name": "string",
              "target_field_id": "string",
              "target_field_name": "string",
              "update_by": "string",
              "update_time": "string"
            }
          ],
          "name": "string",
          "role": "string",
          "source_table_id": "string",
          "source_table_name": "string",
          "source_type": "ONE",
          "target_table_id": "string",
          "target_table_name": "string",
          "target_type": "ONE",
          "tenant_id": "string",
          "update_by": "string",
          "update_time": "string"
        }
      ],
      "self_defined_fields": [
        {
          "fd_name_ch": "string",
          "fd_name_en": "string",
          "fd_value": "string",
          "not_null": true
        }
      ],
      "status": "PUBLISHED",
      "swap_order_id": 0,
      "update_by": "string",
      "update_time": "string"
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
