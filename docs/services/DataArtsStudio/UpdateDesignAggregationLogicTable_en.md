# UpdateDesignAggregationLogicTable

Update the summary table.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/design/aggregation-logic-tables`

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
  --db_name
    required    string    body    Name of the database where the summary table is located.
  --dw_id
    required    string    body    ID of the data connection where the SDR table is located. The value is a 32-digit hexadecimal number.
  --dw_type
    required    string    body    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  --l3_id
    required    string    body    ID of the subject to which the summary table belongs, which is a string. This parameter is mandatory.
  --owner
    required    string    body    Asset owner of the summary table.
  --tb_logic_name
    required    string    body    Chinese name of the summary table, which is used for display.
  --tb_name
    required    string    body    Specifies the English name of the SDR table, which corresponds to the actual physical table name.
  --alias
    optional    string    body    Alias
  --api_id
    optional    string    body    API ID
  --apply_bg
    optional    string    body    Applicable to bg.
  --approval_info.approval_status
    optional    string    body    Service approval status. This parameter is read-only.
    Options:
    - DEVELOPING: being reviewed
    - APPROVED: approved
    - REJECT: rejected
    - WITHDREW: approval cancellation
  --approval_info.approval_time
    optional    string    body    Review time.
  --approval_info.approval_type
    optional    string    body    Service review type.
    Options:
    - PUBLISH: released
    - OFFLINE: offline
  --approval_info.approver
    optional    string    body    Reviewer.
  --approval_info.biz_id
    optional    string    body    Business ID, which is a string
  --approval_info.biz_info
    optional    string    body    Serialized service details. The type is string.
  --approval_info.biz_info_obj
    optional    object    body    Service details. The type is object.
  --approval_info.biz_status
    optional    string    body    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  --approval_info.biz_type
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
  --approval_info.biz_version
    optional    integer    body    Service version.
  --approval_info.create_by
    optional    string    body    Creator.
  --approval_info.directory_path
    optional    string    body    Directory tree.
  --approval_info.email
    optional    string    body    Email address of the reviewer.
  --approval_info.id
    optional    string    body    Application ID, which is a string
  --approval_info.l1
    optional    string    body    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  --approval_info.l2
    optional    string    body    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  --approval_info.l3
    optional    string    body    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  --approval_info.msg
    optional    string    body    Review information.
  --approval_info.name_ch
    optional    string    body    Chinese name of a service.
  --approval_info.name_en
    optional    string    body    English name of a service.
  --approval_info.submit_time
    optional    string    body    Submitted At
  --approval_info.tenant_id
    optional    string    body    Project ID. For details about how to obtain the project ID, see the API path parameter project_id.
  --business_asset
    optional    string    body    Synchronization status.
    Options:
    - NO_NEED: not synchronized
    - CREATE_SUCCESS: The creation is successful.
    - CREATE_FAILED: Creation failed
    - UPDATE_SUCCESS: The update is successful.
    - UPDATE_FAILED: The update fails.
    - SUMMARY_SUCCESS: overall success
    - SUMMARY_FAILED: overall failure
    - RUNNING: overall running
    - OFFLINE: offline
  --compression
    optional    string    body    DWS data compression level. The column compression level is no/low/middle/high, and the row compression level is no/yes.
    Options:
    - NO: no compression
    - YES: indicates that the file is compressed.
    - LOW: low-level compression
    - MIDDLE: medium-level compression
    - HIGH: high-level compression
  --configs
    optional    string    body    Other configurations.
  --create_by
    optional    string    body    Creator of the summary table. This parameter is read-only and does not need to be set during creation and update.
  --create_time
    optional    string    body    Specifies the creation time. This parameter is read-only and does not need to be set during creation and update.
  --data_quality
    optional    string    body    Synchronization status.
    Options:
    - NO_NEED: not synchronized
    - CREATE_SUCCESS: The creation is successful.
    - CREATE_FAILED: Creation failed
    - UPDATE_SUCCESS: The update is successful.
    - UPDATE_FAILED: The update fails.
    - SUMMARY_SUCCESS: overall success
    - SUMMARY_FAILED: overall failure
    - RUNNING: overall running
    - OFFLINE: offline
  --description
    optional    string    body    Description of the summary table.
  --dev_physical_table
    optional    string    body    Synchronization status.
    Options:
    - NO_NEED: not synchronized
    - CREATE_SUCCESS: The creation is successful.
    - CREATE_FAILED: Creation failed
    - UPDATE_SUCCESS: The update is successful.
    - UPDATE_FAILED: The update fails.
    - SUMMARY_SUCCESS: overall success
    - SUMMARY_FAILED: overall failure
    - RUNNING: overall running
    - OFFLINE: offline
  --dev_version
    optional    string    body    Development environment version, which is a read-only string
  --dev_version_name
    optional    string    body    Version name of the development environment, which is read-only
  --dimension_group
    optional    string    body    Granularity ID.
  --dirty_out_database
    optional    string    body    Abnormal data output library.
  --dirty_out_prefix
    optional    string    body    Prefix of an exception table.
  --dirty_out_suffix
    optional    string    body    Suffix of an exception table.
  --dirty_out_switch
    optional    boolean    body    Indicates whether to output abnormal data.
  --distribute
    optional    string    body    DISTRIBUTE BY [HASH(column)|REPLICATION].
    Options:
    - HASH: Hashes specified columns and distributes data to specified DNs through mapping.
    - REPLICATION: Each row in the table exists on all DNs, that is, each DN has complete table data.
  --distribute_column
    optional    string    body    DISTRIBUTE BY HASH column.
  --dlf_task
    optional    string    body    Synchronization status.
    Options:
    - NO_NEED: not synchronized
    - CREATE_SUCCESS: The creation is successful.
    - CREATE_FAILED: Creation failed
    - UPDATE_SUCCESS: The update is successful.
    - UPDATE_FAILED: The update fails.
    - SUMMARY_SUCCESS: overall success
    - SUMMARY_FAILED: overall failure
    - RUNNING: overall running
    - OFFLINE: offline
  --dlf_task_id
    optional    string    body    ID of a DLF job.
  --dw_name
    optional    string    body    Data connection name. This parameter is read-only and does not need to be set when you create or update a data connection.
  --env_type
    optional    string    body    Type of the development and production environment.
    Options:
    - INVALID_TYPE: invalid environment
    - DEV_TYPE: development environment
    - PROD_TYPE: production environment
    - DEV_PROD_TYPE: development and production environment
  --group_code
    optional    string    body    Granularity code, which is read-only.
  --group_name
    optional    string    body    Granularity name, which is read-only.
  --id
    optional    string    body    Unique system ID of the summary table, which is a string. This parameter is mandatory when you update an SDR table and is not required when you create an SDR table.
  --l1
    optional    string    body    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  --l1_id
    optional    string    body    Subject area group ID, which is a string. This parameter is read-only and does not need to be set during creation and update.
  --l2
    optional    string    body    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  --l2_id
    optional    string    body    Subject area ID. This parameter is read-only and does not need to be set during creation and update.
  --l3
    optional    string    body    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  --meta_data_link
    optional    string    body    Synchronization status.
    Options:
    - NO_NEED: not synchronized
    - CREATE_SUCCESS: The creation is successful.
    - CREATE_FAILED: Creation failed
    - UPDATE_SUCCESS: The update is successful.
    - UPDATE_FAILED: The update fails.
    - SUMMARY_SUCCESS: overall success
    - SUMMARY_FAILED: overall failure
    - RUNNING: overall running
    - OFFLINE: offline
  --model.biz_catalog_ids
    optional    string    body    {"l1Ids":[],"l2Ids":[],"l3Ids":[]}: ID list of associated service catalogs.
  --model.create_by
    optional    string    body    Creator.
  --model.create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --model.databases.[N]
    optional    array<string>    body    Array of database names.
  --model.description
    optional    string    body    Description.
  --model.dw_type
    optional    string    body    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  --model.frequent
    optional    boolean    body    Indicates whether it is commonly used.
  --model.id
    optional    string    body    ID, which is a string
  --model.is_physical
    optional    boolean    body    Indicates whether a table is a physical table.
  --model.level
    optional    string    body    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  --model.name
    optional    string    body    Name of the workspace.
  --model.table_model_prefix
    optional    string    body    Model verification prefix. The value contains a maximum of 100 characters, including digits, letters, and underscores (_), and starts with a letter.
  --model.top
    optional    boolean    body    Hierarchical governance.
  --model.type
    optional    string    body    Defines the workspace type enumeration.
    Options:
    - THIRD_NF: relational modeling
    - DIMENSION: dimensional modeling
  --model.update_by
    optional    string    body    Person who updates the information.
  --model.update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --model_id
    optional    string    body    Model ID
  --new_biz.biz_id
    optional    string    body    Business ID, which is a string
  --new_biz.biz_info
    optional    string    body    Business object information.
  --new_biz.biz_type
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
  --new_biz.biz_version
    optional    integer    body    Service version, which is read-only.
  --new_biz.create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --new_biz.id
    optional    string    body    Field ID, which is a string
  --new_biz.status
    optional    string    body    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  --new_biz.update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --obs_location
    optional    string    body    Path of the foreign table.
  --partition_conf
    optional    string    body    Partition expression.
  --physical_table
    optional    string    body    Synchronization status.
    Options:
    - NO_NEED: not synchronized
    - CREATE_SUCCESS: The creation is successful.
    - CREATE_FAILED: Creation failed
    - UPDATE_SUCCESS: The update is successful.
    - UPDATE_FAILED: The update fails.
    - SUMMARY_SUCCESS: overall success
    - SUMMARY_FAILED: overall failure
    - RUNNING: overall running
    - OFFLINE: offline
  --pre_combine_field
    optional    string    body    Version field.
  --prod_version
    optional    string    body    Production environment version, which is a read-only string
  --prod_version_name
    optional    string    body    Version name of the production environment, which is read-only
  --publish_to_dlm
    optional    string    body    Synchronization status.
    Options:
    - NO_NEED: not synchronized
    - CREATE_SUCCESS: The creation is successful.
    - CREATE_FAILED: Creation failed
    - UPDATE_SUCCESS: The update is successful.
    - UPDATE_FAILED: The update fails.
    - SUMMARY_SUCCESS: overall success
    - SUMMARY_FAILED: overall failure
    - RUNNING: overall running
    - OFFLINE: offline
  --quality_id
    optional    string    body    Quality ID, which is a string
  --queue_name
    optional    string    body    Queue required for executing SQL statements through the DLI data connection. This parameter is mandatory when the data connection type is DLI.
  --reversed
    optional    boolean    body    Indicates whether the operation is reverse. This parameter is read-only.
  --schema
    optional    string    body    Specifies the name of the schema where the SDR table is located. This parameter is mandatory for DWS.
  --secret_type
    optional    string    body    Confidentiality type.
    Options:
    - PUBLIC: public
    - SECRET: secret
    - CONFIDENTIAL: confidential
    - SUPER_SECRET: top secret
  --self_defined_fields.[N].fd_name_ch
    optional    string    body    Chinese name of a user-defined item.
  --self_defined_fields.[N].fd_name_en
    optional    string    body    English name of a customized item.
  --self_defined_fields.[N].fd_value
    optional    string    body    Attribute value
  --self_defined_fields.[N].not_null
    optional    boolean    body    Whether a parameter is mandatory.
  --sql
    optional    string    body    SQL statement bound to the SDR table.
  --status
    optional    string    body    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  --summary_status
    optional    string    body    Synchronization status.
    Options:
    - NO_NEED: not synchronized
    - CREATE_SUCCESS: The creation is successful.
    - CREATE_FAILED: Creation failed
    - UPDATE_SUCCESS: The update is successful.
    - UPDATE_FAILED: The update fails.
    - SUMMARY_SUCCESS: overall success
    - SUMMARY_FAILED: overall failure
    - RUNNING: overall running
    - OFFLINE: offline
  --table_attributes.[N].aggregation_logic_table_id
    optional    string    body    ID of the summary table, which is a string
  --table_attributes.[N].alias
    optional    string    body    Alias
  --table_attributes.[N].attribute_type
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
  --table_attributes.[N].data_type
    optional    string    body    Field type
  --table_attributes.[N].data_type_extend
    optional    string    body    Extended field of the data type.
  --table_attributes.[N].description
    optional    string    body    Description.
  --table_attributes.[N].domain_type
    optional    string    body    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  --table_attributes.[N].id
    optional    string    body    ID, which is a string
  --table_attributes.[N].is_partition_key
    optional    boolean    body    Indicates whether the key is a partition key.
  --table_attributes.[N].is_primary_key
    optional    boolean    body    Indicates whether a key is a primary key.
  --table_attributes.[N].name_ch
    optional    string    body    Service attribute.
  --table_attributes.[N].name_en
    optional    string    body    Field name.
  --table_attributes.[N].not_null
    optional    boolean    body    Indicates whether the value is empty.
  --table_attributes.[N].ordinal
    optional    integer    body    Sequence number.
  --table_attributes.[N].quality_infos.[N].alert_conf
    optional    string    body    Configure alarms.
  --table_attributes.[N].quality_infos.[N].attr_id
    optional    string    body    Attribute ID, which is a read-only string
  --table_attributes.[N].quality_infos.[N].biz_type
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
  --table_attributes.[N].quality_infos.[N].create_by
    optional    string    body    Creator, which is read-only.
  --table_attributes.[N].quality_infos.[N].create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --table_attributes.[N].quality_infos.[N].data_quality_id
    optional    string    body    Quality ID, which is a string
  --table_attributes.[N].quality_infos.[N].data_quality_name
    optional    string    body    Quality name.
  --table_attributes.[N].quality_infos.[N].expression
    optional    string    body    Regular expression configuration in regular expression-related validation rules.
  --table_attributes.[N].quality_infos.[N].extend_info
    optional    string    body    Indicates the extension information.
  --table_attributes.[N].quality_infos.[N].from_standard
    optional    boolean    body    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  --table_attributes.[N].quality_infos.[N].id
    optional    string    body    ID, which is a string
  --table_attributes.[N].quality_infos.[N].result_description
    optional    string    body    Result description.
  --table_attributes.[N].quality_infos.[N].show_control
    optional    integer    body    Indicates whether to display the regular expression.
  --table_attributes.[N].quality_infos.[N].table_id
    optional    string    body    Table ID, which is a read-only string
  --table_attributes.[N].quality_infos.[N].update_by
    optional    string    body    Updater, which is read-only.
  --table_attributes.[N].quality_infos.[N].update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --table_attributes.[N].ref_id
    optional    string    body    ID of the object associated with the attribute.
  --table_attributes.[N].ref_name_ch
    optional    string    body    Chinese name of the object associated with the attribute.
  --table_attributes.[N].ref_name_en
    optional    string    body    English name of the object associated with the attribute.
  --table_attributes.[N].secrecy_levels.[N].create_by
    optional    string    body    Creator.
  --table_attributes.[N].secrecy_levels.[N].create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --table_attributes.[N].secrecy_levels.[N].description
    optional    string    body    Confidentiality description.
  --table_attributes.[N].secrecy_levels.[N].id
    optional    string    body    Security level ID, which is a string
  --table_attributes.[N].secrecy_levels.[N].name
    optional    string    body    Confidentiality name.
  --table_attributes.[N].secrecy_levels.[N].new_biz.biz_id
    optional    string    body    Business ID, which is a string
  --table_attributes.[N].secrecy_levels.[N].new_biz.biz_info
    optional    string    body    Business object information.
  --table_attributes.[N].secrecy_levels.[N].new_biz.biz_type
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
  --table_attributes.[N].secrecy_levels.[N].new_biz.biz_version
    optional    integer    body    Service version, which is read-only.
  --table_attributes.[N].secrecy_levels.[N].new_biz.create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --table_attributes.[N].secrecy_levels.[N].new_biz.id
    optional    string    body    Field ID, which is a string
  --table_attributes.[N].secrecy_levels.[N].new_biz.status
    optional    string    body    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  --table_attributes.[N].secrecy_levels.[N].new_biz.update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --table_attributes.[N].secrecy_levels.[N].slevel
    optional    integer    body    Confidentiality level.
  --table_attributes.[N].secrecy_levels.[N].update_by
    optional    string    body    Person who updates the information.
  --table_attributes.[N].secrecy_levels.[N].update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --table_attributes.[N].secrecy_levels.[N].uuid
    optional    string    body    Data security primary key.
  --table_attributes.[N].stand_row_id
    optional    string    body    ID of the associated data standard, which is a string
  --table_attributes.[N].stand_row_name
    optional    string    body    Name of the associated data standard. This parameter is read-only.
  --table_type
    optional    string    body    Table type
  --table_version
    optional    integer    body    If this parameter is set to 2, the summary table is generated and read-only.
  --tb_guid
    optional    string    body    GUID of the created data catalog technology asset after the table is released. This parameter is read-only and does not need to be set during creation and update.
  --tb_id
    optional    string    body    Specifies the ID of the table created by the summary table. It is an internal service ID and is read-only. You do not need to set this parameter when creating or updating a table.
  --tb_logic_guid
    optional    string    body    GUID of the created data catalog service asset after the table is released. This parameter is read-only and does not need to be set during creation and update.
  --technical_asset
    optional    string    body    Synchronization status.
    Options:
    - NO_NEED: not synchronized
    - CREATE_SUCCESS: The creation is successful.
    - CREATE_FAILED: Creation failed
    - UPDATE_SUCCESS: The update is successful.
    - UPDATE_FAILED: The update fails.
    - SUMMARY_SUCCESS: overall success
    - SUMMARY_FAILED: overall failure
    - RUNNING: overall running
    - OFFLINE: offline
  --time_period.aggregation_logic_table_id
    optional    string    body    ID of the summary table, which is a string
  --time_period.alias
    optional    string    body    Alias
  --time_period.attribute_type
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
  --time_period.data_type
    optional    string    body    Field type
  --time_period.data_type_extend
    optional    string    body    Extended field of the data type.
  --time_period.description
    optional    string    body    Description.
  --time_period.domain_type
    optional    string    body    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  --time_period.id
    optional    string    body    ID, which is a string
  --time_period.is_partition_key
    optional    boolean    body    Indicates whether the key is a partition key.
  --time_period.is_primary_key
    optional    boolean    body    Indicates whether a key is a primary key.
  --time_period.name_ch
    optional    string    body    Service attribute.
  --time_period.name_en
    optional    string    body    Field name.
  --time_period.not_null
    optional    boolean    body    Indicates whether the value is empty.
  --time_period.ordinal
    optional    integer    body    Sequence number.
  --time_period.quality_infos.[N].alert_conf
    optional    string    body    Configure alarms.
  --time_period.quality_infos.[N].attr_id
    optional    string    body    Attribute ID, which is a read-only string
  --time_period.quality_infos.[N].biz_type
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
  --time_period.quality_infos.[N].create_by
    optional    string    body    Creator, which is read-only.
  --time_period.quality_infos.[N].create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --time_period.quality_infos.[N].data_quality_id
    optional    string    body    Quality ID, which is a string
  --time_period.quality_infos.[N].data_quality_name
    optional    string    body    Quality name.
  --time_period.quality_infos.[N].expression
    optional    string    body    Regular expression configuration in regular expression-related validation rules.
  --time_period.quality_infos.[N].extend_info
    optional    string    body    Indicates the extension information.
  --time_period.quality_infos.[N].from_standard
    optional    boolean    body    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  --time_period.quality_infos.[N].id
    optional    string    body    ID, which is a string
  --time_period.quality_infos.[N].result_description
    optional    string    body    Result description.
  --time_period.quality_infos.[N].show_control
    optional    integer    body    Indicates whether to display the regular expression.
  --time_period.quality_infos.[N].table_id
    optional    string    body    Table ID, which is a read-only string
  --time_period.quality_infos.[N].update_by
    optional    string    body    Updater, which is read-only.
  --time_period.quality_infos.[N].update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --time_period.ref_id
    optional    string    body    ID of the object associated with the attribute.
  --time_period.ref_name_ch
    optional    string    body    Chinese name of the object associated with the attribute.
  --time_period.ref_name_en
    optional    string    body    English name of the object associated with the attribute.
  --time_period.secrecy_levels.[N].create_by
    optional    string    body    Creator.
  --time_period.secrecy_levels.[N].create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --time_period.secrecy_levels.[N].description
    optional    string    body    Confidentiality description.
  --time_period.secrecy_levels.[N].id
    optional    string    body    Security level ID, which is a string
  --time_period.secrecy_levels.[N].name
    optional    string    body    Confidentiality name.
  --time_period.secrecy_levels.[N].new_biz.biz_id
    optional    string    body    Business ID, which is a string
  --time_period.secrecy_levels.[N].new_biz.biz_info
    optional    string    body    Business object information.
  --time_period.secrecy_levels.[N].new_biz.biz_type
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
  --time_period.secrecy_levels.[N].new_biz.biz_version
    optional    integer    body    Service version, which is read-only.
  --time_period.secrecy_levels.[N].new_biz.create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --time_period.secrecy_levels.[N].new_biz.id
    optional    string    body    Field ID, which is a string
  --time_period.secrecy_levels.[N].new_biz.status
    optional    string    body    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  --time_period.secrecy_levels.[N].new_biz.update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --time_period.secrecy_levels.[N].slevel
    optional    integer    body    Confidentiality level.
  --time_period.secrecy_levels.[N].update_by
    optional    string    body    Person who updates the information.
  --time_period.secrecy_levels.[N].update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --time_period.secrecy_levels.[N].uuid
    optional    string    body    Data security primary key.
  --time_period.stand_row_id
    optional    string    body    ID of the associated data standard, which is a string
  --time_period.stand_row_name
    optional    string    body    Name of the associated data standard. This parameter is read-only.
  --update_time
    optional    string    body    Specifies the update time. This parameter is read-only and does not need to be set during creation and update.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio UpdateDesignAggregationLogicTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio UpdateDesignAggregationLogicTable --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alias": "value",
    "api_id": "value",
    "apply_bg": "value",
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
    "business_asset": "value",
    "compression": "value",
    "configs": "value",
    "create_by": "value",
    "create_time": "value",
    "data_quality": "value",
    "db_name": "value",
    "description": "value",
    "dev_physical_table": "value",
    "dev_version": "value",
    "dev_version_name": "value",
    "dimension_group": "value",
    "dirty_out_database": "value",
    "dirty_out_prefix": "value",
    "dirty_out_suffix": "value",
    "dirty_out_switch": true,
    "distribute": "value",
    "distribute_column": "value",
    "dlf_task": "value",
    "dlf_task_id": "value",
    "dw_id": "value",
    "dw_name": "value",
    "dw_type": "value",
    "env_type": "value",
    "group_code": "value",
    "group_name": "value",
    "id": "value",
    "l1": "value",
    "l1_id": "value",
    "l2": "value",
    "l2_id": "value",
    "l3": "value",
    "l3_id": "value",
    "meta_data_link": "value",
    "model": {
      "biz_catalog_ids": "value",
      "create_by": "value",
      "create_time": "value",
      "databases": [
        {}
      ],
      "description": "value",
      "dw_type": "value",
      "frequent": true,
      "id": "value",
      "is_physical": true,
      "level": "value",
      "name": "value",
      "table_model_prefix": "value",
      "top": true,
      "type": "value",
      "update_by": "value",
      "update_time": "value"
    },
    "model_id": "value",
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
    "obs_location": "value",
    "owner": "value",
    "partition_conf": "value",
    "physical_table": "value",
    "pre_combine_field": "value",
    "prod_version": "value",
    "prod_version_name": "value",
    "publish_to_dlm": "value",
    "quality_id": "value",
    "queue_name": "value",
    "reversed": true,
    "schema": "value",
    "secret_type": "value",
    "self_defined_fields": [
      {
        "fd_name_ch": "value",
        "fd_name_en": "value",
        "fd_value": "value",
        "not_null": true
      }
    ],
    "sql": "value",
    "status": "value",
    "summary_status": "value",
    "table_attributes": [
      {
        "aggregation_logic_table_id": "value",
        "alias": "value",
        "attribute_type": "value",
        "data_type": "value",
        "data_type_extend": "value",
        "description": "value",
        "domain_type": "value",
        "id": "value",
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
        "ref_id": "value",
        "ref_name_ch": "value",
        "ref_name_en": "value",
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
        "stand_row_id": "value",
        "stand_row_name": "value"
      }
    ],
    "table_type": "value",
    "table_version": 1,
    "tb_guid": "value",
    "tb_id": "value",
    "tb_logic_guid": "value",
    "tb_logic_name": "value",
    "tb_name": "value",
    "technical_asset": "value",
    "time_period": {
      "aggregation_logic_table_id": "value",
      "alias": "value",
      "attribute_type": "value",
      "data_type": "value",
      "data_type_extend": "value",
      "description": "value",
      "domain_type": "value",
      "id": "value",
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
      "ref_id": "value",
      "ref_name_ch": "value",
      "ref_name_en": "value",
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
      "stand_row_id": "value",
      "stand_row_name": "value"
    },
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
hcloud DataArtsStudio UpdateDesignAggregationLogicTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    object    Returned data information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {}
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
