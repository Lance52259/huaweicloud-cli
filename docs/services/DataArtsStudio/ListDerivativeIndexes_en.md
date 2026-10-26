# ListDerivativeIndexes

Search for derivative metrics by name, creator, reviewer, status, modification time, and l3Id.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/design/derivative-indexs`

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
  --all_metrics
    optional    boolean    query    Indicates whether to query compound metrics.
  --approver
    optional    string    query    Query by reviewer.
  --atomic_index_id
    optional    string    query    ID of the atomic metric based on which dimension attributes are queried. The ID is a string.
  --begin_time
    optional    string    query    Left boundary of time filtering. This parameter is used together with end_time. Only time range filtering is supported. Unilateral filtering is invalid. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --create_by
    optional    string    query    Query by creator.
  --dimension_group
    optional    string    query    Query dimension attributes based on the dimension granularity.
  --dimension_id
    optional    string    query    ID of the dimension based on which dimension attributes are queried. The ID is a string.
  --dw_type
    optional    string    query    Data Connection Type
  --end_time
    optional    string    query    Right boundary for time filtering. This parameter is used together with begin_time to support only time range filtering. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --l3_id
    optional    string    query    ID of business object l3, which is a string
  --limit
    optional    integer    query    Number of records to be queried on each page, that is, Y records to be queried. The default value is 50, and the value range is [1,100].
  --name
    optional    string    query    Fuzzy query by name or code.
  --offset
    optional    integer    query    Start coordinate of the query, that is, the number of skipped data records. The value can only be 0 or an integer multiple of limit. If the value does not meet the requirement, the value is rounded down. The default value is 0.
  --status
    optional    string    query    Specifies the service status.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be approved
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be approved
    - OFFLINE: offline
    - REJECT: rejected
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListDerivativeIndexes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListDerivativeIndexes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "all_metrics": true,
    "approver": "value",
    "atomic_index_id": "value",
    "begin_time": "value",
    "create_by": "value",
    "dimension_group": "value",
    "dimension_id": "value",
    "dw_type": "value",
    "end_time": "value",
    "l3_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListDerivativeIndexes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.records.[N].id
    string    Derivative metric ID, which is a string. This parameter is mandatory for update.
  data.value.records.[N].name_en
    string    Derivative metric name in English
  data.value.records.[N].name_ch
    string    Derivative metric name
  data.value.records.[N].description
    string    Description, which is read-only.
  data.value.records.[N].create_by
    string    Creator.
  data.value.records.[N].data_type
    string    Field type
  data.value.records.[N].l1_id
    string    Subject area group ID, which is a read-only string
  data.value.records.[N].l2_id
    string    Subject area ID. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].l3_id
    string    Business object GUID, which is a string
  data.value.records.[N].status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].atomic_index_id
    string    Atomic metric ID, which is a string
  data.value.records.[N].time_condition_id
    string    Time filter ID, which is a string
  data.value.records.[N].time_field_id
    string    ID of the field associated with the time filter, which is a string
  data.value.records.[N].time_field_name
    string    Name of the field associated with the time filter. This parameter is read-only.
  data.value.records.[N].common_conditions.[N].name
    string    Name.
  data.value.records.[N].common_conditions.[N].field_ids.[N]
    array<string>    Field ID, in the format table_id.field_id.
  data.value.records.[N].common_conditions.[N].field_names.[N]
    array<string>    Field name information. Format: Table name.Field name.
  data.value.records.[N].common_conditions.[N].cal_exp
    string    Calculation expression, for example, '${table_id.column_id} > 1', where table_id indicates the ID of the table to which the referenced field belongs and column_id indicates the ID of the referenced field.
  data.value.records.[N].common_conditions.[N].cal_fn_ids.[N]
    array<string>    Reference function ID, which is a string
  data.value.records.[N].common_conditions.[N].front_configs
    string    Frontend expression configuration, which is used for front-end data restoration.
  data.value.records.[N].common_conditions.[N].id
    string    General filter ID, which is a read-only string
  data.value.records.[N].dimension_groups.[N].group_id
    string    Dimension group ID.
  data.value.records.[N].dimension_groups.[N].role
    string    Dimension role.
  data.value.records.[N].dimension_groups.[N].dimension_id
    string    Dimension ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies_id
    string    Dimension level ID, which is a string
  data.value.records.[N].dimension_groups.[N].ordinal
    integer    Sequence number, which is read-only.
  data.value.records.[N].dimension_groups.[N].group_name
    string    Name of a dimension group.
  data.value.records.[N].dimension_groups.[N].group_code
    string    Dimension group code.
  data.value.records.[N].dimension_groups.[N].biz_type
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
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].id
    string    ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].name
    string    Level name.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].id
    string    ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].hierarchies_id
    string    Level ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr_id
    string    Attribute ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].level
    integer    Indicates the layer.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr_name_en
    string    Referenced attribute code.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr_name_ch
    string    Referenced attribute name, which is read-only.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attr_ids.[N]
    array<string>    Details attribute ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attr_name_ens.[N]
    array<string>    Details attribute in English.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attr_name_chs.[N]
    array<string>    Details attribute in Chinese, which is read-only.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.id
    string    ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.dimension_id
    string    Dimension ID, which is a read-only string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.code_table_field_id
    string    Lookup table attribute ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.name_en
    string    Field name.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.name_ch
    string    Service attribute.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.description
    string    Description.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.create_by
    string    Creator.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.data_type
    string    Field type
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.is_biz_primary
    boolean    Indicates whether it is a service primary key.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.is_partition_key
    boolean    Indicates whether to partition.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.ordinal
    integer    Sequence number.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.not_null
    boolean    Indicates whether the value is empty.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].id
    string    ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].biz_type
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
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].result_description
    string    Result description.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].id
    string    Security level ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].name
    string    Confidentiality name.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_info
    string    Business object information.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.alias
    string    Alias
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].id
    string    ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].dimension_id
    string    Dimension ID, which is a read-only string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].code_table_field_id
    string    Lookup table attribute ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].name_en
    string    Field name.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].name_ch
    string    Service attribute.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].description
    string    Description.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].create_by
    string    Creator.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].data_type
    string    Field type
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].is_biz_primary
    boolean    Indicates whether it is a service primary key.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].is_partition_key
    boolean    Indicates whether to partition.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].not_null
    boolean    Indicates whether the value is empty.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].id
    string    ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].biz_type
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
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].result_description
    string    Result description.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].id
    string    Security level ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].name
    string    Confidentiality name.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_info
    string    Business object information.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].alias
    string    Alias
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].create_by
    string    Creator.
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].dimension_groups.[N].l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.records.[N].dimension_groups.[N].l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].dimension_groups.[N].l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].dimension_groups.[N].l1_id
    string    Subject area group ID, which is a read-only string
  data.value.records.[N].dimension_groups.[N].l2_id
    string    Subject area ID. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].dimension_groups.[N].l3_id
    string    Business object ID, which is a read-only string
  data.value.records.[N].dimension_groups.[N].dw_type
    string    Data connection type.
  data.value.records.[N].dimension_groups.[N].id
    string    Level ID, which is a read-only string
  data.value.records.[N].monitor.id
    string    ID, which is a string
  data.value.records.[N].monitor.other_metric_ids.[N]
    array<string>    ID of another metric, which is a string
  data.value.records.[N].monitor.other_metric_names.[N]
    array<string>    Name of another indicator. This parameter is read-only.
  data.value.records.[N].monitor.other_compound_metric_ids.[N]
    array<string>    ID of another compound metric, which is a string
  data.value.records.[N].monitor.other_compound_metric_names.[N]
    array<string>    Name of another compound metric.
  data.value.records.[N].monitor.expression
    string    Alarm expression.
  data.value.records.[N].monitor.metric_id
    string    Mount pointer ID, which is a string
  data.value.records.[N].monitor.front_configs
    string    Frontend expression configuration, which is used for front-end data restoration.
  data.value.records.[N].monitor.metric_type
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
  data.value.records.[N].atomic_index.id
    string    ID, which is a string
  data.value.records.[N].atomic_index.name_en
    string    Indicates the English name of an atomic metric.
  data.value.records.[N].atomic_index.name_ch
    string    Indicates the English name of an atomic metric.
  data.value.records.[N].atomic_index.description
    string    Description.
  data.value.records.[N].atomic_index.create_by
    string    Creator.
  data.value.records.[N].atomic_index.cal_exp
    string    Calculation expression, for example, 'sum(${fact_column_id})', where **fact_column_id** indicates the ID of the referenced field in the fact table
  data.value.records.[N].atomic_index.cal_fn_ids.[N]
    array<string>    Reference function ID, which is a string
  data.value.records.[N].atomic_index.l1_id
    string    Subject area group ID, which is a read-only string
  data.value.records.[N].atomic_index.l2_id
    string    Subject area ID. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].atomic_index.l3_id
    string    Business object GUID, which is a string
  data.value.records.[N].atomic_index.table_id
    string    Fact table ID, which is a string
  data.value.records.[N].atomic_index.tb_name
    string    Name of a fact table.
  data.value.records.[N].atomic_index.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.records.[N].atomic_index.field_ids.[N]
    array<string>    Field ID, which is a string
  data.value.records.[N].atomic_index.field_names.[N]
    array<string>    Field name.
  data.value.records.[N].atomic_index.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].atomic_index.biz_type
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
  data.value.records.[N].atomic_index.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].atomic_index.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].atomic_index.l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.records.[N].atomic_index.l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].atomic_index.l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].atomic_index.approval_info.id
    string    Application ID, which is a string
  data.value.records.[N].atomic_index.approval_info.tenant_id
    string    Project ID. For details about how to obtain the project ID, see the API path parameter project_id.
  data.value.records.[N].atomic_index.approval_info.name_ch
    string    Chinese name of a service.
  data.value.records.[N].atomic_index.approval_info.name_en
    string    English name of a service.
  data.value.records.[N].atomic_index.approval_info.biz_id
    string    Business ID, which is a string
  data.value.records.[N].atomic_index.approval_info.biz_type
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
  data.value.records.[N].atomic_index.approval_info.biz_info
    string    Serialized service details. The type is string.
  data.value.records.[N].atomic_index.approval_info.biz_info_obj
    object    Service details. The type is object.
  data.value.records.[N].atomic_index.approval_info.biz_version
    integer    Service version.
  data.value.records.[N].atomic_index.approval_info.biz_status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].atomic_index.approval_info.approval_status
    string    Service approval status. This parameter is read-only.
    Options:
    - DEVELOPING: being reviewed
    - APPROVED: approved
    - REJECT: rejected
    - WITHDREW: approval cancellation
  data.value.records.[N].atomic_index.approval_info.approval_type
    string    Service review type.
    Options:
    - PUBLISH: released
    - OFFLINE: offline
  data.value.records.[N].atomic_index.approval_info.submit_time
    string    Submitted At
  data.value.records.[N].atomic_index.approval_info.create_by
    string    Creator.
  data.value.records.[N].atomic_index.approval_info.l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.records.[N].atomic_index.approval_info.l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].atomic_index.approval_info.l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].atomic_index.approval_info.approval_time
    string    Review time.
  data.value.records.[N].atomic_index.approval_info.approver
    string    Reviewer.
  data.value.records.[N].atomic_index.approval_info.email
    string    Email address of the reviewer.
  data.value.records.[N].atomic_index.approval_info.msg
    string    Review information.
  data.value.records.[N].atomic_index.approval_info.directory_path
    string    Directory tree.
  data.value.records.[N].atomic_index.new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].atomic_index.new_biz.biz_type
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
  data.value.records.[N].atomic_index.new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].atomic_index.new_biz.biz_info
    string    Business object information.
  data.value.records.[N].atomic_index.new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].atomic_index.new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].atomic_index.new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].atomic_index.new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].time_condition_name
    string    Time filter name. This parameter is read-only.
  data.value.records.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.records.[N].l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].summary_table_id
    string    Summary table ID, which is a read-only string
  data.value.records.[N].approval_info.id
    string    Application ID, which is a string
  data.value.records.[N].approval_info.tenant_id
    string    Project ID. For details about how to obtain the project ID, see the API path parameter project_id.
  data.value.records.[N].approval_info.name_ch
    string    Chinese name of a service.
  data.value.records.[N].approval_info.name_en
    string    English name of a service.
  data.value.records.[N].approval_info.biz_id
    string    Business ID, which is a string
  data.value.records.[N].approval_info.biz_type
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
  data.value.records.[N].approval_info.biz_info
    string    Serialized service details. The type is string.
  data.value.records.[N].approval_info.biz_info_obj
    object    Service details. The type is object.
  data.value.records.[N].approval_info.biz_version
    integer    Service version.
  data.value.records.[N].approval_info.biz_status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].approval_info.approval_status
    string    Service approval status. This parameter is read-only.
    Options:
    - DEVELOPING: being reviewed
    - APPROVED: approved
    - REJECT: rejected
    - WITHDREW: approval cancellation
  data.value.records.[N].approval_info.approval_type
    string    Service review type.
    Options:
    - PUBLISH: released
    - OFFLINE: offline
  data.value.records.[N].approval_info.submit_time
    string    Submitted At
  data.value.records.[N].approval_info.create_by
    string    Creator.
  data.value.records.[N].approval_info.l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.records.[N].approval_info.l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].approval_info.l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].approval_info.approval_time
    string    Review time.
  data.value.records.[N].approval_info.approver
    string    Reviewer.
  data.value.records.[N].approval_info.email
    string    Email address of the reviewer.
  data.value.records.[N].approval_info.msg
    string    Review information.
  data.value.records.[N].approval_info.directory_path
    string    Directory tree.
  data.value.records.[N].new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].new_biz.biz_type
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
  data.value.records.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].new_biz.biz_info
    string    Business object information.
  data.value.records.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.total
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "string"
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
