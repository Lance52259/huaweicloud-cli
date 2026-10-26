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
      "approval_status": "value",
      "approval_time": "value",
      "approval_type": "value",
      "approver": "value",
      "biz_id": "value",
      "biz_info": "value",
      "biz_info_obj": "value",
      "biz_status": "value",
      "biz_type": "value",
      "biz_version": 1,
      "create_by": "value",
      "directory_path": "value",
      "email": "value",
      "id": "value",
      "l1": "value",
      "l2": "value",
      "l3": "value",
      "msg": "value",
      "name_ch": "value",
      "name_en": "value",
      "submit_time": "value",
      "tenant_id": "value"
    },
    "atomic_index": {
      "approval_info": {
        "approval_status": "value",
        "approval_time": "value",
        "approval_type": "value",
        "approver": "value",
        "biz_id": "value",
        "biz_info": "value",
        "biz_info_obj": "value",
        "biz_status": "value",
        "biz_type": "value",
        "biz_version": 1,
        "create_by": "value",
        "directory_path": "value",
        "email": "value",
        "id": "value",
        "l1": "value",
        "l2": "value",
        "l3": "value",
        "msg": "value",
        "name_ch": "value",
        "name_en": "value",
        "submit_time": "value",
        "tenant_id": "value"
      },
      "biz_type": "value",
      "cal_exp": "value",
      "cal_fn_ids": [
        {}
      ],
      "create_by": "value",
      "create_time": "value",
      "description": "value",
      "dw_type": "value",
      "field_ids": [
        {}
      ],
      "field_names": [
        {}
      ],
      "id": "value",
      "l1": "value",
      "l1_id": "value",
      "l2": "value",
      "l2_id": "value",
      "l3": "value",
      "l3_id": "value",
      "name_ch": "value",
      "name_en": "value",
      "new_biz": {
        "biz_id": "value",
        "biz_info": "value",
        "biz_type": "value",
        "biz_version": 1,
        "create_time": "value",
        "id": "value",
        "status": "value",
        "update_time": "value"
      },
      "status": "value",
      "table_id": "value",
      "tb_name": "value",
      "update_time": "value"
    },
    "atomic_index_id": "value",
    "common_conditions": [
      {
        "cal_exp": "value",
        "cal_fn_ids": [
          {}
        ],
        "field_ids": [
          {}
        ],
        "field_names": [
          {}
        ],
        "front_configs": "value",
        "id": "value",
        "name": "value"
      }
    ],
    "create_by": "value",
    "create_time": "value",
    "data_type": "value",
    "description": "value",
    "dimension_groups": [
      {
        "biz_type": "value",
        "dimension_id": "value",
        "dw_type": "value",
        "group_code": "value",
        "group_id": "value",
        "group_name": "value",
        "hierarchies": [
          {
            "attrs": [
              {
                "attr": {
                  "alias": "value",
                  "code_table_field_id": "value",
                  "create_by": "value",
                  "create_time": "value",
                  "data_type": "value",
                  "data_type_extend": "value",
                  "description": "value",
                  "dimension_id": "value",
                  "domain_type": "value",
                  "id": "value",
                  "is_biz_primary": true,
                  "is_partition_key": true,
                  "is_primary_key": true,
                  "name_ch": "value",
                  "name_en": "value",
                  "not_null": true,
                  "ordinal": 1,
                  "quality_infos": [
                    {
                      "alert_conf": "value",
                      "attr_id": "value",
                      "biz_type": "value",
                      "create_by": "value",
                      "create_time": "value",
                      "data_quality_id": "value",
                      "data_quality_name": "value",
                      "expression": "value",
                      "extend_info": "value",
                      "from_standard": true,
                      "id": "value",
                      "result_description": "value",
                      "show_control": 1,
                      "table_id": "value",
                      "update_by": "value",
                      "update_time": "value"
                    }
                  ],
                  "secrecy_levels": [
                    {
                      "create_by": "value",
                      "create_time": "value",
                      "description": "value",
                      "id": "value",
                      "name": "value",
                      "new_biz": {
                        "biz_id": "value",
                        "biz_info": "value",
                        "biz_type": "value",
                        "biz_version": 1,
                        "create_time": "value",
                        "id": "value",
                        "status": "value",
                        "update_time": "value"
                      },
                      "slevel": 1,
                      "update_by": "value",
                      "update_time": "value",
                      "uuid": "value"
                    }
                  ],
                  "self_defined_fields": [
                    {
                      "fd_name_ch": "value",
                      "fd_name_en": "value",
                      "fd_value": "value",
                      "not_null": true
                    }
                  ],
                  "stand_row_id": "value",
                  "stand_row_name": "value",
                  "status": "value",
                  "update_time": "value"
                },
                "attr_id": "value",
                "attr_name_ch": "value",
                "attr_name_en": "value",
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
                    "alias": "value",
                    "code_table_field_id": "value",
                    "create_by": "value",
                    "create_time": "value",
                    "data_type": "value",
                    "data_type_extend": "value",
                    "description": "value",
                    "dimension_id": "value",
                    "domain_type": "value",
                    "id": "value",
                    "is_biz_primary": true,
                    "is_partition_key": true,
                    "is_primary_key": true,
                    "name_ch": "value",
                    "name_en": "value",
                    "not_null": true,
                    "ordinal": 1,
                    "quality_infos": [
                      {
                        "alert_conf": "value",
                        "attr_id": "value",
                        "biz_type": "value",
                        "create_by": "value",
                        "create_time": "value",
                        "data_quality_id": "value",
                        "data_quality_name": "value",
                        "expression": "value",
                        "extend_info": "value",
                        "from_standard": true,
                        "id": "value",
                        "result_description": "value",
                        "show_control": 1,
                        "table_id": "value",
                        "update_by": "value",
                        "update_time": "value"
                      }
                    ],
                    "secrecy_levels": [
                      {
                        "create_by": "value",
                        "create_time": "value",
                        "description": "value",
                        "id": "value",
                        "name": "value",
                        "new_biz": {
                          "biz_id": "value",
                          "biz_info": "value",
                          "biz_type": "value",
                          "biz_version": 1,
                          "create_time": "value",
                          "id": "value",
                          "status": "value",
                          "update_time": "value"
                        },
                        "slevel": 1,
                        "update_by": "value",
                        "update_time": "value",
                        "uuid": "value"
                      }
                    ],
                    "self_defined_fields": [
                      {
                        "fd_name_ch": "value",
                        "fd_name_en": "value",
                        "fd_value": "value",
                        "not_null": true
                      }
                    ],
                    "stand_row_id": "value",
                    "stand_row_name": "value",
                    "status": "value",
                    "update_time": "value"
                  }
                ],
                "hierarchies_id": "value",
                "id": "value",
                "level": 1
              }
            ],
            "create_by": "value",
            "create_time": "value",
            "id": "value",
            "name": "value",
            "update_by": "value",
            "update_time": "value"
          }
        ],
        "hierarchies_id": "value",
        "id": "value",
        "l1": "value",
        "l1_id": "value",
        "l2": "value",
        "l2_id": "value",
        "l3": "value",
        "l3_id": "value",
        "ordinal": 1,
        "role": "value"
      }
    ],
    "id": "value",
    "l1": "value",
    "l1_id": "value",
    "l2": "value",
    "l2_id": "value",
    "l3": "value",
    "l3_id": "value",
    "monitor": {
      "expression": "value",
      "front_configs": "value",
      "id": "value",
      "metric_id": "value",
      "metric_type": "value",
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
    "name_ch": "value",
    "name_en": "value",
    "new_biz": {
      "biz_id": "value",
      "biz_info": "value",
      "biz_type": "value",
      "biz_version": 1,
      "create_time": "value",
      "id": "value",
      "status": "value",
      "update_time": "value"
    },
    "status": "value",
    "summary_table_id": "value",
    "time_condition_id": "value",
    "time_condition_name": "value",
    "time_field_id": "value",
    "time_field_name": "value",
    "update_time": "value"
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
