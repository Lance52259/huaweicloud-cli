# CreateDesignDerivativeIndex

This API is used to create a derivative metric.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/design/derivative-indexs`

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
  --[N].approval_info.approval_status
    optional    string    body    Service approval status. This parameter is read-only.
    Options:
    - DEVELOPING: being reviewed
    - APPROVED: approved
    - REJECT: rejected
    - WITHDREW: approval cancellation
  --[N].approval_info.approval_time
    optional    string    body    Review time.
  --[N].approval_info.approval_type
    optional    string    body    Service review type.
    Options:
    - PUBLISH: released
    - OFFLINE: offline
  --[N].approval_info.approver
    optional    string    body    Reviewer.
  --[N].approval_info.biz_id
    optional    string    body    Business ID, which is a string
  --[N].approval_info.biz_info
    optional    string    body    Serialized service details. The type is string.
  --[N].approval_info.biz_info_obj
    optional    object    body    Service details. The type is object.
  --[N].approval_info.biz_status
    optional    string    body    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  --[N].approval_info.biz_type
    optional    string    body    Business entity type.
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
  --[N].approval_info.biz_version
    optional    integer    body    Service version.
  --[N].approval_info.create_by
    optional    string    body    Creator.
  --[N].approval_info.directory_path
    optional    string    body    Directory tree.
  --[N].approval_info.email
    optional    string    body    Email address of the reviewer.
  --[N].approval_info.id
    optional    string    body    Application ID, which is a string
  --[N].approval_info.l1
    optional    string    body    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  --[N].approval_info.l2
    optional    string    body    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  --[N].approval_info.l3
    optional    string    body    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  --[N].approval_info.msg
    optional    string    body    Review information.
  --[N].approval_info.name_ch
    optional    string    body    Chinese name of a service.
  --[N].approval_info.name_en
    optional    string    body    English name of a service.
  --[N].approval_info.submit_time
    optional    string    body    Submitted At
  --[N].approval_info.tenant_id
    optional    string    body    Project ID. For details about how to obtain the project ID, see the API path parameter project_id.
  --[N].atomic_index.approval_info.approval_status
    optional    string    body    Service approval status. This parameter is read-only.
    Options:
    - DEVELOPING: being reviewed
    - APPROVED: approved
    - REJECT: rejected
    - WITHDREW: approval cancellation
  --[N].atomic_index.approval_info.approval_time
    optional    string    body    Review time.
  --[N].atomic_index.approval_info.approval_type
    optional    string    body    Service review type.
    Options:
    - PUBLISH: released
    - OFFLINE: offline
  --[N].atomic_index.approval_info.approver
    optional    string    body    Reviewer.
  --[N].atomic_index.approval_info.biz_id
    optional    string    body    Business ID, which is a string
  --[N].atomic_index.approval_info.biz_info
    optional    string    body    Serialized service details. The type is string.
  --[N].atomic_index.approval_info.biz_info_obj
    optional    object    body    Service details. The type is object.
  --[N].atomic_index.approval_info.biz_status
    optional    string    body    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  --[N].atomic_index.approval_info.biz_type
    optional    string    body    Business entity type.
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
  --[N].atomic_index.approval_info.biz_version
    optional    integer    body    Service version.
  --[N].atomic_index.approval_info.create_by
    optional    string    body    Creator.
  --[N].atomic_index.approval_info.directory_path
    optional    string    body    Directory tree.
  --[N].atomic_index.approval_info.email
    optional    string    body    Email address of the reviewer.
  --[N].atomic_index.approval_info.id
    optional    string    body    Application ID, which is a string
  --[N].atomic_index.approval_info.l1
    optional    string    body    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  --[N].atomic_index.approval_info.l2
    optional    string    body    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  --[N].atomic_index.approval_info.l3
    optional    string    body    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  --[N].atomic_index.approval_info.msg
    optional    string    body    Review information.
  --[N].atomic_index.approval_info.name_ch
    optional    string    body    Chinese name of a service.
  --[N].atomic_index.approval_info.name_en
    optional    string    body    English name of a service.
  --[N].atomic_index.approval_info.submit_time
    optional    string    body    Submitted At
  --[N].atomic_index.approval_info.tenant_id
    optional    string    body    Project ID. For details about how to obtain the project ID, see the API path parameter project_id.
  --[N].atomic_index.biz_type
    optional    string    body    Business entity type.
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
  --[N].atomic_index.cal_exp
    optional    string    body    Calculation expression, for example, 'sum(${fact_column_id})', where **fact_column_id** indicates the ID of the referenced field in the fact table
  --[N].atomic_index.cal_fn_ids.[N]
    optional    array<string>    body    Reference function ID, which is a string
  --[N].atomic_index.create_by
    optional    string    body    Creator.
  --[N].atomic_index.create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].atomic_index.description
    optional    string    body    Description.
  --[N].atomic_index.dw_type
    optional    string    body    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  --[N].atomic_index.field_ids.[N]
    optional    array<string>    body    Field ID, which is a string
  --[N].atomic_index.field_names.[N]
    optional    array<string>    body    Field name.
  --[N].atomic_index.id
    optional    string    body    ID, which is a string
  --[N].atomic_index.l1
    optional    string    body    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  --[N].atomic_index.l1_id
    optional    string    body    Subject area group ID, which is a read-only string
  --[N].atomic_index.l2
    optional    string    body    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  --[N].atomic_index.l2_id
    optional    string    body    Subject area ID. This parameter is read-only and does not need to be set during creation and update.
  --[N].atomic_index.l3
    optional    string    body    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  --[N].atomic_index.l3_id
    optional    string    body    Business object GUID, which is a string
  --[N].atomic_index.name_ch
    optional    string    body    Indicates the English name of an atomic metric.
  --[N].atomic_index.name_en
    optional    string    body    Indicates the English name of an atomic metric.
  --[N].atomic_index.new_biz.biz_id
    optional    string    body    Business ID, which is a string
  --[N].atomic_index.new_biz.biz_info
    optional    string    body    Business object information.
  --[N].atomic_index.new_biz.biz_type
    optional    string    body    Business entity type.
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
  --[N].atomic_index.new_biz.biz_version
    optional    integer    body    Service version, which is read-only.
  --[N].atomic_index.new_biz.create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].atomic_index.new_biz.id
    optional    string    body    Field ID, which is a string
  --[N].atomic_index.new_biz.status
    optional    string    body    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  --[N].atomic_index.new_biz.update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].atomic_index.status
    optional    string    body    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  --[N].atomic_index.table_id
    optional    string    body    Fact table ID, which is a string
  --[N].atomic_index.tb_name
    optional    string    body    Name of a fact table.
  --[N].atomic_index.update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].atomic_index_id
    optional    string    body    Atomic metric ID, which is a string
  --[N].common_conditions.[N].cal_exp
    optional    string    body    Calculation expression, for example, '${table_id.column_id} > 1', where table_id indicates the ID of the table to which the referenced field belongs and column_id indicates the ID of the referenced field.
  --[N].common_conditions.[N].cal_fn_ids.[N]
    optional    array<string>    body    Reference function ID, which is a string
  --[N].common_conditions.[N].field_ids.[N]
    optional    array<string>    body    Field ID, in the format table_id.field_id.
  --[N].common_conditions.[N].field_names.[N]
    optional    array<string>    body    Field name information. Format: Table name.Field name.
  --[N].common_conditions.[N].front_configs
    optional    string    body    Frontend expression configuration, which is used for front-end data restoration.
  --[N].common_conditions.[N].id
    optional    string    body    General filter ID, which is a read-only string
  --[N].common_conditions.[N].name
    optional    string    body    Name.
  --[N].create_by
    optional    string    body    Creator.
  --[N].create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].data_type
    optional    string    body    Field type
  --[N].description
    optional    string    body    Description, which is read-only.
  --[N].dimension_groups.[N].biz_type
    optional    string    body    Business entity type.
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
  --[N].dimension_groups.[N].dimension_id
    optional    string    body    Dimension ID, which is a string
  --[N].dimension_groups.[N].dw_type
    optional    string    body    Data connection type.
  --[N].dimension_groups.[N].group_code
    optional    string    body    Dimension group code.
  --[N].dimension_groups.[N].group_id
    optional    string    body    Dimension group ID.
  --[N].dimension_groups.[N].group_name
    optional    string    body    Name of a dimension group.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.alias
    optional    string    body    Alias
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.code_table_field_id
    optional    string    body    Lookup table attribute ID, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.create_by
    optional    string    body    Creator.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.data_type
    optional    string    body    Field type
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.data_type_extend
    optional    string    body    Extended field of the data type.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.description
    optional    string    body    Description.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.dimension_id
    optional    string    body    Dimension ID, which is a read-only string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.domain_type
    optional    string    body    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.id
    optional    string    body    ID, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.is_biz_primary
    optional    boolean    body    Indicates whether it is a service primary key.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.is_partition_key
    optional    boolean    body    Indicates whether to partition.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.is_primary_key
    optional    boolean    body    Indicates whether a key is a primary key.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.name_ch
    optional    string    body    Service attribute.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.name_en
    optional    string    body    Field name.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.not_null
    optional    boolean    body    Indicates whether the value is empty.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.ordinal
    optional    integer    body    Sequence number.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].alert_conf
    optional    string    body    Configure alarms.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].attr_id
    optional    string    body    Attribute ID, which is a read-only string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].biz_type
    optional    string    body    Business entity type.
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
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_by
    optional    string    body    Creator, which is read-only.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_id
    optional    string    body    Quality ID, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_name
    optional    string    body    Quality name.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].expression
    optional    string    body    Regular expression configuration in regular expression-related validation rules.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].extend_info
    optional    string    body    Indicates the extension information.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].from_standard
    optional    boolean    body    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].id
    optional    string    body    ID, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].result_description
    optional    string    body    Result description.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].show_control
    optional    integer    body    Indicates whether to display the regular expression.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].table_id
    optional    string    body    Table ID, which is a read-only string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_by
    optional    string    body    Updater, which is read-only.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_by
    optional    string    body    Creator.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].description
    optional    string    body    Confidentiality description.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].id
    optional    string    body    Security level ID, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].name
    optional    string    body    Confidentiality name.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_id
    optional    string    body    Business ID, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_info
    optional    string    body    Business object information.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_type
    optional    string    body    Business entity type.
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
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_version
    optional    integer    body    Service version, which is read-only.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.id
    optional    string    body    Field ID, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.status
    optional    string    body    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].slevel
    optional    integer    body    Confidentiality level.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_by
    optional    string    body    Person who updates the information.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].uuid
    optional    string    body    Data security primary key.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_ch
    optional    string    body    Chinese name of a user-defined item.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_en
    optional    string    body    English name of a customized item.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_value
    optional    string    body    Attribute value
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].not_null
    optional    boolean    body    Whether a parameter is mandatory.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.stand_row_id
    optional    string    body    ID of the associated data standard, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.stand_row_name
    optional    string    body    Name of the associated data standard. This parameter is read-only.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.status
    optional    string    body    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr_id
    optional    string    body    Attribute ID, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr_name_ch
    optional    string    body    Referenced attribute name, which is read-only.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr_name_en
    optional    string    body    Referenced attribute code.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attr_ids.[N]
    optional    array<string>    body    Details attribute ID, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attr_name_chs.[N]
    optional    array<string>    body    Details attribute in Chinese, which is read-only.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attr_name_ens.[N]
    optional    array<string>    body    Details attribute in English.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].alias
    optional    string    body    Alias
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].code_table_field_id
    optional    string    body    Lookup table attribute ID, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].create_by
    optional    string    body    Creator.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].data_type
    optional    string    body    Field type
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].data_type_extend
    optional    string    body    Extended field of the data type.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].description
    optional    string    body    Description.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].dimension_id
    optional    string    body    Dimension ID, which is a read-only string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].domain_type
    optional    string    body    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].id
    optional    string    body    ID, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].is_biz_primary
    optional    boolean    body    Indicates whether it is a service primary key.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].is_partition_key
    optional    boolean    body    Indicates whether to partition.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].is_primary_key
    optional    boolean    body    Indicates whether a key is a primary key.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].name_ch
    optional    string    body    Service attribute.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].name_en
    optional    string    body    Field name.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].not_null
    optional    boolean    body    Indicates whether the value is empty.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].ordinal
    optional    integer    body    Sequence number.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].alert_conf
    optional    string    body    Configure alarms.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].attr_id
    optional    string    body    Attribute ID, which is a read-only string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].biz_type
    optional    string    body    Business entity type.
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
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_by
    optional    string    body    Creator, which is read-only.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_id
    optional    string    body    Quality ID, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_name
    optional    string    body    Quality name.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].expression
    optional    string    body    Regular expression configuration in regular expression-related validation rules.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].extend_info
    optional    string    body    Indicates the extension information.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].from_standard
    optional    boolean    body    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].id
    optional    string    body    ID, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].result_description
    optional    string    body    Result description.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].show_control
    optional    integer    body    Indicates whether to display the regular expression.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].table_id
    optional    string    body    Table ID, which is a read-only string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_by
    optional    string    body    Updater, which is read-only.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_by
    optional    string    body    Creator.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].description
    optional    string    body    Confidentiality description.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].id
    optional    string    body    Security level ID, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].name
    optional    string    body    Confidentiality name.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_id
    optional    string    body    Business ID, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_info
    optional    string    body    Business object information.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_type
    optional    string    body    Business entity type.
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
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_version
    optional    integer    body    Service version, which is read-only.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.id
    optional    string    body    Field ID, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.status
    optional    string    body    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].slevel
    optional    integer    body    Confidentiality level.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_by
    optional    string    body    Person who updates the information.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].uuid
    optional    string    body    Data security primary key.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_ch
    optional    string    body    Chinese name of a user-defined item.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_en
    optional    string    body    English name of a customized item.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_value
    optional    string    body    Attribute value
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].not_null
    optional    boolean    body    Whether a parameter is mandatory.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_id
    optional    string    body    ID of the associated data standard, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_name
    optional    string    body    Name of the associated data standard. This parameter is read-only.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].status
    optional    string    body    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].hierarchies_id
    optional    string    body    Level ID, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].id
    optional    string    body    ID, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].level
    optional    integer    body    Indicates the layer.
  --[N].dimension_groups.[N].hierarchies.[N].create_by
    optional    string    body    Creator.
  --[N].dimension_groups.[N].hierarchies.[N].create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].dimension_groups.[N].hierarchies.[N].id
    optional    string    body    ID, which is a string
  --[N].dimension_groups.[N].hierarchies.[N].name
    optional    string    body    Level name.
  --[N].dimension_groups.[N].hierarchies.[N].update_by
    optional    string    body    Person who updates the information.
  --[N].dimension_groups.[N].hierarchies.[N].update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].dimension_groups.[N].hierarchies_id
    optional    string    body    Dimension level ID, which is a string
  --[N].dimension_groups.[N].id
    optional    string    body    Level ID, which is a read-only string
  --[N].dimension_groups.[N].l1
    optional    string    body    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  --[N].dimension_groups.[N].l1_id
    optional    string    body    Subject area group ID, which is a read-only string
  --[N].dimension_groups.[N].l2
    optional    string    body    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  --[N].dimension_groups.[N].l2_id
    optional    string    body    Subject area ID. This parameter is read-only and does not need to be set during creation and update.
  --[N].dimension_groups.[N].l3
    optional    string    body    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  --[N].dimension_groups.[N].l3_id
    optional    string    body    Business object ID, which is a read-only string
  --[N].dimension_groups.[N].ordinal
    optional    integer    body    Sequence number, which is read-only.
  --[N].dimension_groups.[N].role
    optional    string    body    Dimension role.
  --[N].id
    optional    string    body    Derivative metric ID, which is a string. This parameter is mandatory for update.
  --[N].l1
    optional    string    body    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  --[N].l1_id
    optional    string    body    Subject area group ID, which is a read-only string
  --[N].l2
    optional    string    body    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  --[N].l2_id
    optional    string    body    Subject area ID. This parameter is read-only and does not need to be set during creation and update.
  --[N].l3
    optional    string    body    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  --[N].l3_id
    optional    string    body    Business object GUID, which is a string
  --[N].monitor.expression
    optional    string    body    Alarm expression.
  --[N].monitor.front_configs
    optional    string    body    Frontend expression configuration, which is used for front-end data restoration.
  --[N].monitor.id
    optional    string    body    ID, which is a string
  --[N].monitor.metric_id
    optional    string    body    Mount pointer ID, which is a string
  --[N].monitor.metric_type
    optional    string    body    Business entity type.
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
  --[N].monitor.other_compound_metric_ids.[N]
    optional    array<string>    body    ID of another compound metric, which is a string
  --[N].monitor.other_compound_metric_names.[N]
    optional    array<string>    body    Name of another compound metric.
  --[N].monitor.other_metric_ids.[N]
    optional    array<string>    body    ID of another metric, which is a string
  --[N].monitor.other_metric_names.[N]
    optional    array<string>    body    Name of another indicator. This parameter is read-only.
  --[N].name_ch
    optional    string    body    Derivative metric name
  --[N].name_en
    optional    string    body    Derivative metric name in English
  --[N].new_biz.biz_id
    optional    string    body    Business ID, which is a string
  --[N].new_biz.biz_info
    optional    string    body    Business object information.
  --[N].new_biz.biz_type
    optional    string    body    Business entity type.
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
  --[N].new_biz.biz_version
    optional    integer    body    Service version, which is read-only.
  --[N].new_biz.create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].new_biz.id
    optional    string    body    Field ID, which is a string
  --[N].new_biz.status
    optional    string    body    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  --[N].new_biz.update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --[N].status
    optional    string    body    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  --[N].summary_table_id
    optional    string    body    Summary table ID, which is a read-only string
  --[N].time_condition_id
    optional    string    body    Time filter ID, which is a string
  --[N].time_condition_name
    optional    string    body    Time filter name. This parameter is read-only.
  --[N].time_field_id
    optional    string    body    ID of the field associated with the time filter, which is a string
  --[N].time_field_name
    optional    string    body    Name of the field associated with the time filter. This parameter is read-only.
  --[N].update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio CreateDesignDerivativeIndex --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateDesignDerivativeIndex --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "approval_info": {
      "approval_status": "DEVELOPING",
      "approval_time": "2021-08-09T10:45:53+08:00",
      "approval_type": "PUBLISH",
      "approver": "user_abc",
      "biz_id": "767881541136298009",
      "biz_info": "{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1622188710000,\"l3Id\":\"767858832775983104\",\"l2Id\":\"767858832750817280\",\"alias\":null,\"extendInfo\":\"{\\\"columnTag\\\":\\\" \\\",\\\"tableTag\\\":\\\" \\\",\\\"dirtyOutDatabase\\\":\\\"\\\",\\\"dirtyOutPrefix\\\":\\\"\\\",\\\"dirtyOutSuffix\\\":\\\"\\\",\\\"dirtyOutSwitch\\\":\\\"false\\\"}\",\"id\":\"767881541136298009\",\"description\":\"bnvdxcf\",\"tenantId\":\"62099355b894428e8916573ae635f1f9-workspace-81925a12ee4641f695d2f8d0112b33a4\",\"tbName\":\"dwi_taxi_trip_data\",\"tbLogicName\":\"Standard trip data\",\"owner\":\"CLOUDBU_TIXA_DATA\",\"queueName\":\"default\",\"schema\":\"\",\"dbName\":\"autotest\",\"distribute\":null,\"distributeColumn\":null,\"dwId\":\"8a94804c753782fb017540fdd3d1001a\",\"dwName\":\"dws\",\"dwType\":\"DWS\",\"physicalTable\":\"CREATE_SUCCESS\",\"technicalAsset\":\"UPDATE_SUCCESS\",\"businessAsset\":\"UPDATE_SUCCESS\",\"metaDataLink\":\"UPDATE_SUCCESS\",\"dataQuality\":\"UPDATE_SUCCESS\",\"dlfTask\":\"NO_NEED\",\"summaryStatus\":\"SUMMARY_SUCCESS\",\"publishToDlm\":null,\"apiId\":null,\"tbLogicGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"tbGuid\":\"461539cc-9e0c-43e0-ae03-947f2b325d4a\",\"tbId\":\"NativeTable-8a94804c753782fb017540fdd3d1001a-autotest-dwi_taxi_trip_data\",\"partitionConf\":\"\",\"qualityOwner\":null,\"qualityId\":\"791335443617796097\",\"useRecentlyPartition\":false,\"reversed\":null,\"dirtyOutSwitch\":false,\"dirtyOutDatabase\":\"\",\"dirtyOutPrefix\":\"\",\"dirtyOutSuffix\":\"\",\"dlfTaskId\":null,\"selfDefinedFields\":null,\"scheduleTime\":null,\"modelId\":\"767857927888449536\",\"parentTableId\":null,\"parentTableName\":null,\"parentTableCode\":null,\"logicTbName\":\"Standard trip data\",\"logicTbGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"logicTbId\":null,\"bizCatalogId\":\"767858832775983104\",\"bizCatalogGuid\":null,\"catalogPath\":\"{\\\"l1Id\\\":\\\"767858832738234368\\\",\\\"l2Id\\\":\\\"767858832750817280\\\",\\\"l3Id\\\":\\\"767858832775983104\\\",\\\"l4Id\\\":\\\"\\\",\\\"l5Id\\\":\\\"\\\",\\\"l6Id\\\":\\\"\\\",\\\"l7Id\\\":\\\"\\\"}\",\"secretType\":\"PUBLIC\",\"tableType\":\"MANAGED\",\"dataFormat\":\"Parquet\",\"configs\":\"{}\",\"obsBucket\":null,\"obsLocation\":null,\"approval\":null,\"tags\":[],\"attributes\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136297993\",\"nameEn\":\"vendor_id\",\"nameCh\":\"Vendor ID\",\"description\":null,\"obsLocation\":\"Vendor ID\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":1,\"tableModelId\":null,\"standRowId\":\"767881011295039488\",\"standRowName\":\"Vendor\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298028\",\"nameEn\":\"tpep_pickup_datetime\",\"nameCh\":\"Pickup time\",\"description\":null,\"obsLocation\":\"Pickup time\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":2,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298063\",\"nameEn\":\"tpep_dropoff_datetime\",\"nameCh\":\"Drop-off time\",\"description\":null,\"obsLocation\":\"Drop-off time\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":3,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298098\",\"nameEn\":\"passenger_count\",\"nameCh\":\"Number of passengers\",\"description\":null,\"obsLocation\":\"Number of passengers\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":4,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"ei_dlf_l00341563\",\"updateBy\":\"ei_dlf_l00341563\",\"createTime\":1622274591202,\"updateTime\":1622274591202,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"846326339438075904\",\"tableId\":\"767881541136298009\",\"attrId\":\"767881541136298098\",\"bizType\":\"TABLE_MODEL_ATTRIBUTE\",\"tenantId\":null,\"dataQualityId\":\"5\",\"dataQualityName\":\"Field with a null value\",\"alertConf\":\"${3}\u003e0.5\",\"resultDescription\":\"Number of rows with a null value : ${1}, Total number of rows : ${2}, Null value rate : ${3}\",\"extendInfo\":null,\"codeTableInfo\":null,\"expression\":null,\"fromStandard\":null,\"showControl\":0,\"nameEn\":\"Field with a null value\",\"nameCh\":\"Field with a null value\",\"status\":null,\"lastL2Id\":null}],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492318\",\"nameEn\":\"trip_distance\",\"nameCh\":\"Trip distance\",\"description\":null,\"obsLocation\":\"Trip distance\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":5,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492353\",\"nameEn\":\"rate_code_id\",\"nameCh\":\"Rate code ID\",\"description\":null,\"obsLocation\":\"Rate code ID\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":6,\"tableModelId\":null,\"standRowId\":\"767881010837860352\",\"standRowName\":\"Rate code ID\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492388\",\"nameEn\":\"store_fwd_flag\",\"nameCh\":\"Storage forwarding flag\",\"description\":null,\"obsLocation\":\"Storage forwarding flag\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":7,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492423\",\"nameEn\":\"pu_location_id\",\"nameCh\":\"Pickup location\",\"description\":null,\"obsLocation\":\"Pickup location\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":8,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686621\",\"nameEn\":\"do_location_id\",\"nameCh\":\"Drop-off location\",\"description\":null,\"obsLocation\":\"Drop-off location\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":9,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686656\",\"nameEn\":\"payment_type\",\"nameCh\":\"Payment type\",\"description\":null,\"obsLocation\":\"Payment type\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":10,\"tableModelId\":null,\"standRowId\":\"767881011072741376\",\"standRowName\":\"Payment method\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686691\",\"nameEn\":\"fare_amount\",\"nameCh\":\"Fare amount\",\"description\":null,\"obsLocation\":\"Fare amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":11,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686726\",\"nameEn\":\"extra\",\"nameCh\":\"Extra fee\",\"description\":null,\"obsLocation\":\"Extra fee\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":12,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880926\",\"nameEn\":\"mta_tax\",\"nameCh\":\"MTA tax\",\"description\":null,\"obsLocation\":\"MTA tax\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":13,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880961\",\"nameEn\":\"tip_amount\",\"nameCh\":\"Tip amount\",\"description\":null,\"obsLocation\":\"Tip amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":14,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880996\",\"nameEn\":\"tolls_amount\",\"nameCh\":\"Toll\",\"description\":null,\"obsLocation\":\"Toll\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":15,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148881031\",\"nameEn\":\"improvement_surcharge\",\"nameCh\":\"Improvement surcharge\",\"description\":null,\"obsLocation\":\"Improvement surcharge\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":16,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541153075209\",\"nameEn\":\"total_amount\",\"nameCh\":\"Total amount\",\"description\":null,\"obsLocation\":\"Total amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":17,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null}],\"relations\":[],\"reverseRelations\":[],\"mappings\":null,\"isPartition\":false,\"partition\":false,\"nameEn\":\"dwi_taxi_trip_data\",\"nameCh\":\"Standard trip data\",\"tagList\":[],\"lastL2Id\":\"767858832750817280\"}",
      "biz_info_obj": "value",
      "biz_status": "PUBLISHED",
      "biz_type": "TABLE_MODE",
      "biz_version": 0,
      "create_by": "user_aaa",
      "directory_path": "Urban traffic/trip records",
      "email": "tony7@hh.com",
      "id": "874242076399796224",
      "l1": "Urban traffic",
      "l2": "Trip Record",
      "l3": "stand_stroke",
      "msg": "Fast Approval OK.",
      "name_ch": "standard trip data",
      "name_en": "dwi_taxi_trip_data",
      "submit_time": "2021-08-09T10:45:53+08:00",
      "tenant_id": "0833a5737480d53b2f25c010dc1a7b88-workspace-9ce2cfd08fda4f3b95faa5ba65fa5ec3"
    },
    "atomic_index": {
      "approval_info": {
        "approval_status": "DEVELOPING",
        "approval_time": "2021-08-09T10:45:53+08:00",
        "approval_type": "PUBLISH",
        "approver": "user_abc",
        "biz_id": "767881541136298009",
        "biz_info": "{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1622188710000,\"l3Id\":\"767858832775983104\",\"l2Id\":\"767858832750817280\",\"alias\":null,\"extendInfo\":\"{\\\"columnTag\\\":\\\" \\\",\\\"tableTag\\\":\\\" \\\",\\\"dirtyOutDatabase\\\":\\\"\\\",\\\"dirtyOutPrefix\\\":\\\"\\\",\\\"dirtyOutSuffix\\\":\\\"\\\",\\\"dirtyOutSwitch\\\":\\\"false\\\"}\",\"id\":\"767881541136298009\",\"description\":\"bnvdxcf\",\"tenantId\":\"62099355b894428e8916573ae635f1f9-workspace-81925a12ee4641f695d2f8d0112b33a4\",\"tbName\":\"dwi_taxi_trip_data\",\"tbLogicName\":\"Standard trip data\",\"owner\":\"CLOUDBU_TIXA_DATA\",\"queueName\":\"default\",\"schema\":\"\",\"dbName\":\"autotest\",\"distribute\":null,\"distributeColumn\":null,\"dwId\":\"8a94804c753782fb017540fdd3d1001a\",\"dwName\":\"dws\",\"dwType\":\"DWS\",\"physicalTable\":\"CREATE_SUCCESS\",\"technicalAsset\":\"UPDATE_SUCCESS\",\"businessAsset\":\"UPDATE_SUCCESS\",\"metaDataLink\":\"UPDATE_SUCCESS\",\"dataQuality\":\"UPDATE_SUCCESS\",\"dlfTask\":\"NO_NEED\",\"summaryStatus\":\"SUMMARY_SUCCESS\",\"publishToDlm\":null,\"apiId\":null,\"tbLogicGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"tbGuid\":\"461539cc-9e0c-43e0-ae03-947f2b325d4a\",\"tbId\":\"NativeTable-8a94804c753782fb017540fdd3d1001a-autotest-dwi_taxi_trip_data\",\"partitionConf\":\"\",\"qualityOwner\":null,\"qualityId\":\"791335443617796097\",\"useRecentlyPartition\":false,\"reversed\":null,\"dirtyOutSwitch\":false,\"dirtyOutDatabase\":\"\",\"dirtyOutPrefix\":\"\",\"dirtyOutSuffix\":\"\",\"dlfTaskId\":null,\"selfDefinedFields\":null,\"scheduleTime\":null,\"modelId\":\"767857927888449536\",\"parentTableId\":null,\"parentTableName\":null,\"parentTableCode\":null,\"logicTbName\":\"Standard trip data\",\"logicTbGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"logicTbId\":null,\"bizCatalogId\":\"767858832775983104\",\"bizCatalogGuid\":null,\"catalogPath\":\"{\\\"l1Id\\\":\\\"767858832738234368\\\",\\\"l2Id\\\":\\\"767858832750817280\\\",\\\"l3Id\\\":\\\"767858832775983104\\\",\\\"l4Id\\\":\\\"\\\",\\\"l5Id\\\":\\\"\\\",\\\"l6Id\\\":\\\"\\\",\\\"l7Id\\\":\\\"\\\"}\",\"secretType\":\"PUBLIC\",\"tableType\":\"MANAGED\",\"dataFormat\":\"Parquet\",\"configs\":\"{}\",\"obsBucket\":null,\"obsLocation\":null,\"approval\":null,\"tags\":[],\"attributes\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136297993\",\"nameEn\":\"vendor_id\",\"nameCh\":\"Vendor ID\",\"description\":null,\"obsLocation\":\"Vendor ID\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":1,\"tableModelId\":null,\"standRowId\":\"767881011295039488\",\"standRowName\":\"Vendor\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298028\",\"nameEn\":\"tpep_pickup_datetime\",\"nameCh\":\"Pickup time\",\"description\":null,\"obsLocation\":\"Pickup time\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":2,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298063\",\"nameEn\":\"tpep_dropoff_datetime\",\"nameCh\":\"Drop-off time\",\"description\":null,\"obsLocation\":\"Drop-off time\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":3,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298098\",\"nameEn\":\"passenger_count\",\"nameCh\":\"Number of passengers\",\"description\":null,\"obsLocation\":\"Number of passengers\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":4,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"ei_dlf_l00341563\",\"updateBy\":\"ei_dlf_l00341563\",\"createTime\":1622274591202,\"updateTime\":1622274591202,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"846326339438075904\",\"tableId\":\"767881541136298009\",\"attrId\":\"767881541136298098\",\"bizType\":\"TABLE_MODEL_ATTRIBUTE\",\"tenantId\":null,\"dataQualityId\":\"5\",\"dataQualityName\":\"Field with a null value\",\"alertConf\":\"${3}\u003e0.5\",\"resultDescription\":\"Number of rows with a null value : ${1}, Total number of rows : ${2}, Null value rate : ${3}\",\"extendInfo\":null,\"codeTableInfo\":null,\"expression\":null,\"fromStandard\":null,\"showControl\":0,\"nameEn\":\"Field with a null value\",\"nameCh\":\"Field with a null value\",\"status\":null,\"lastL2Id\":null}],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492318\",\"nameEn\":\"trip_distance\",\"nameCh\":\"Trip distance\",\"description\":null,\"obsLocation\":\"Trip distance\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":5,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492353\",\"nameEn\":\"rate_code_id\",\"nameCh\":\"Rate code ID\",\"description\":null,\"obsLocation\":\"Rate code ID\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":6,\"tableModelId\":null,\"standRowId\":\"767881010837860352\",\"standRowName\":\"Rate code ID\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492388\",\"nameEn\":\"store_fwd_flag\",\"nameCh\":\"Storage forwarding flag\",\"description\":null,\"obsLocation\":\"Storage forwarding flag\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":7,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492423\",\"nameEn\":\"pu_location_id\",\"nameCh\":\"Pickup location\",\"description\":null,\"obsLocation\":\"Pickup location\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":8,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686621\",\"nameEn\":\"do_location_id\",\"nameCh\":\"Drop-off location\",\"description\":null,\"obsLocation\":\"Drop-off location\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":9,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686656\",\"nameEn\":\"payment_type\",\"nameCh\":\"Payment type\",\"description\":null,\"obsLocation\":\"Payment type\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":10,\"tableModelId\":null,\"standRowId\":\"767881011072741376\",\"standRowName\":\"Payment method\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686691\",\"nameEn\":\"fare_amount\",\"nameCh\":\"Fare amount\",\"description\":null,\"obsLocation\":\"Fare amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":11,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686726\",\"nameEn\":\"extra\",\"nameCh\":\"Extra fee\",\"description\":null,\"obsLocation\":\"Extra fee\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":12,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880926\",\"nameEn\":\"mta_tax\",\"nameCh\":\"MTA tax\",\"description\":null,\"obsLocation\":\"MTA tax\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":13,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880961\",\"nameEn\":\"tip_amount\",\"nameCh\":\"Tip amount\",\"description\":null,\"obsLocation\":\"Tip amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":14,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880996\",\"nameEn\":\"tolls_amount\",\"nameCh\":\"Toll\",\"description\":null,\"obsLocation\":\"Toll\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":15,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148881031\",\"nameEn\":\"improvement_surcharge\",\"nameCh\":\"Improvement surcharge\",\"description\":null,\"obsLocation\":\"Improvement surcharge\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":16,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541153075209\",\"nameEn\":\"total_amount\",\"nameCh\":\"Total amount\",\"description\":null,\"obsLocation\":\"Total amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":17,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null}],\"relations\":[],\"reverseRelations\":[],\"mappings\":null,\"isPartition\":false,\"partition\":false,\"nameEn\":\"dwi_taxi_trip_data\",\"nameCh\":\"Standard trip data\",\"tagList\":[],\"lastL2Id\":\"767858832750817280\"}",
        "biz_info_obj": "value",
        "biz_status": "PUBLISHED",
        "biz_type": "TABLE_MODE",
        "biz_version": 0,
        "create_by": "user_aaa",
        "directory_path": "Urban traffic/trip records",
        "email": "tony7@hh.com",
        "id": "874242076399796224",
        "l1": "Urban traffic",
        "l2": "Trip Record",
        "l3": "stand_stroke",
        "msg": "Fast Approval OK.",
        "name_ch": "standard trip data",
        "name_en": "dwi_taxi_trip_data",
        "submit_time": "2021-08-09T10:45:53+08:00",
        "tenant_id": "0833a5737480d53b2f25c010dc1a7b88-workspace-9ce2cfd08fda4f3b95faa5ba65fa5ec3"
      },
      "biz_type": "TABLE_MODE",
      "cal_exp": "string",
      "cal_fn_ids": [
        {}
      ],
      "create_by": "string",
      "create_time": "string",
      "description": "string",
      "dw_type": "MRS_HIVE",
      "field_ids": [
        {}
      ],
      "field_names": [
        {}
      ],
      "id": "string",
      "l1": "Urban traffic",
      "l1_id": "string",
      "l2": "Trip Record",
      "l2_id": "873232716601204736",
      "l3": "stand_stroke",
      "l3_id": "string",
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
      "status": "PUBLISHED",
      "table_id": "string",
      "tb_name": "string",
      "update_time": "string"
    },
    "atomic_index_id": "string",
    "common_conditions": [
      {
        "cal_exp": "string",
        "cal_fn_ids": [
          {}
        ],
        "field_ids": [
          {}
        ],
        "field_names": [
          {}
        ],
        "front_configs": "string",
        "id": "string",
        "name": "string"
      }
    ],
    "create_by": "string",
    "create_time": "string",
    "data_type": "string",
    "description": "string",
    "dimension_groups": [
      {
        "biz_type": "TABLE_MODE",
        "dimension_id": "string",
        "dw_type": "string",
        "group_code": "string",
        "group_id": "string",
        "group_name": "string",
        "hierarchies": [
          {
            "attrs": [
              {
                "attr": {
                  "alias": "string",
                  "code_table_field_id": "string",
                  "create_by": "string",
                  "create_time": "string",
                  "data_type": "string",
                  "data_type_extend": "string",
                  "description": "string",
                  "dimension_id": "string",
                  "domain_type": "NUMBER",
                  "id": "string",
                  "is_biz_primary": true,
                  "is_partition_key": true,
                  "is_primary_key": true,
                  "name_ch": "string",
                  "name_en": "string",
                  "not_null": true,
                  "ordinal": 0,
                  "quality_infos": [
                    {
                      "alert_conf": "string",
                      "attr_id": "string",
                      "biz_type": "TABLE_MODE",
                      "create_by": "string",
                      "create_time": "string",
                      "data_quality_id": "string",
                      "data_quality_name": "string",
                      "expression": "string",
                      "extend_info": "string",
                      "from_standard": true,
                      "id": "string",
                      "result_description": "string",
                      "show_control": 0,
                      "table_id": "string",
                      "update_by": "string",
                      "update_time": "string"
                    }
                  ],
                  "secrecy_levels": [
                    {
                      "create_by": "string",
                      "create_time": "string",
                      "description": "string",
                      "id": "string",
                      "name": "string",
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
                      "slevel": 0,
                      "update_by": "string",
                      "update_time": "string",
                      "uuid": "string"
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
                  "stand_row_id": "string",
                  "stand_row_name": "string",
                  "status": "PUBLISHED",
                  "update_time": "string"
                },
                "attr_id": "string",
                "attr_name_ch": "string",
                "attr_name_en": "string",
                "detail_attr_ids": [
                  {}
                ],
                "detail_attr_name_chs": [
                  {}
                ],
                "detail_attr_name_ens": [
                  {}
                ],
                "detail_attrs": [
                  {
                    "alias": "string",
                    "code_table_field_id": "string",
                    "create_by": "string",
                    "create_time": "string",
                    "data_type": "string",
                    "data_type_extend": "string",
                    "description": "string",
                    "dimension_id": "string",
                    "domain_type": "NUMBER",
                    "id": "string",
                    "is_biz_primary": true,
                    "is_partition_key": true,
                    "is_primary_key": true,
                    "name_ch": "string",
                    "name_en": "string",
                    "not_null": true,
                    "ordinal": 0,
                    "quality_infos": [
                      {
                        "alert_conf": "string",
                        "attr_id": "string",
                        "biz_type": "TABLE_MODE",
                        "create_by": "string",
                        "create_time": "string",
                        "data_quality_id": "string",
                        "data_quality_name": "string",
                        "expression": "string",
                        "extend_info": "string",
                        "from_standard": true,
                        "id": "string",
                        "result_description": "string",
                        "show_control": 0,
                        "table_id": "string",
                        "update_by": "string",
                        "update_time": "string"
                      }
                    ],
                    "secrecy_levels": [
                      {
                        "create_by": "string",
                        "create_time": "string",
                        "description": "string",
                        "id": "string",
                        "name": "string",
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
                        "slevel": 0,
                        "update_by": "string",
                        "update_time": "string",
                        "uuid": "string"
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
                    "stand_row_id": "string",
                    "stand_row_name": "string",
                    "status": "PUBLISHED",
                    "update_time": "string"
                  }
                ],
                "hierarchies_id": "string",
                "id": "string",
                "level": 0
              }
            ],
            "create_by": "string",
            "create_time": "string",
            "id": "string",
            "name": "string",
            "update_by": "string",
            "update_time": "string"
          }
        ],
        "hierarchies_id": "string",
        "id": "string",
        "l1": "Urban traffic",
        "l1_id": "string",
        "l2": "Trip Record",
        "l2_id": "873232716601204736",
        "l3": "stand_stroke",
        "l3_id": "string",
        "ordinal": 0,
        "role": "string"
      }
    ],
    "id": "string",
    "l1": "Urban traffic",
    "l1_id": "string",
    "l2": "Trip Record",
    "l2_id": "873232716601204736",
    "l3": "stand_stroke",
    "l3_id": "string",
    "monitor": {
      "expression": "string",
      "front_configs": "string",
      "id": "string",
      "metric_id": "string",
      "metric_type": "TABLE_MODE",
      "other_compound_metric_ids": [
        {}
      ],
      "other_compound_metric_names": [
        {}
      ],
      "other_metric_ids": [
        {}
      ],
      "other_metric_names": [
        {}
      ]
    },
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
    "status": "PUBLISHED",
    "summary_table_id": "string",
    "time_condition_id": "string",
    "time_condition_name": "string",
    "time_field_id": "string",
    "time_field_name": "string",
    "update_time": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio CreateDesignDerivativeIndex --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.id
    string    Batch approval ID, which is a string
  data.value.tenant_id
    string    Project ID.
  data.value.group_id
    string    Group ID, which is a string
  data.value.biz_name
    string    Service name.
  data.value.biz_id
    string    Business ID, which is a string
  data.value.operation_status
    string    Operation result type enumeration. RUNNING(Running), SUCCESS(Operation succeeded), and FAILED(Operation failed).
    Options:
    - RUNNING: The task is running.
    - SUCCESS: The operation is successful.
    - FAILED: The operation fails.
  data.value.operation_type
    string    Indicates the type.
  data.value.biz_info
    string    Service details.
  data.value.create_by
    string    Creator.
  data.value.remark
    string    Indicates the remark information.
  data.value.total
    integer    Total number.
  data.value.success
    integer    Number of successful operations.
  data.value.failed
    integer    Indicates the number of failed operations.
  data.value.rate
    string    Indicates the current progress.
  data.value.logs
    string    Logs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": {
      "biz_id": "string",
      "biz_info": "string",
      "biz_name": "string",
      "create_by": "string",
      "failed": 0,
      "group_id": "string",
      "groups": [
        null
      ],
      "id": "string",
      "logs": "string",
      "operation_status": "RUNNING",
      "operation_type": "string",
      "rate": "string",
      "remark": "string",
      "success": 0,
      "tenant_id": "string",
      "total": 0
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
