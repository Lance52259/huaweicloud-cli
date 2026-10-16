# CountTableModels

Statistics in a single model.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/design/table-models/statistic`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --model_id
    optional    string    query    ID of the relational model based on which statistics are queried. The ID is a string.
```

## Examples

```bash
hcloud DataArtsStudio CountTableModels --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.value.total.all_col_num
    string    Total number of fields, which is a string
  data.value.total.col_num
    string    Number of associated standard fields, which is a string
  data.value.total.coverage
    number    Standard coverage.
  data.value.total.details.[N].id
    string    L1 ID, which is a string
  data.value.total.details.[N].name
    string    L1 name.
  data.value.total.details.[N].tb_logic_guid
    string    GUID of the logical entity after the table is released.
  data.value.total.details.[N].quality_id
    string    Quality ID.
  data.value.total.details.[N].reversed
    boolean    Indicates whether it is reverse.
  data.value.total.details.[N].partition_conf
    string    Partition expression.
  data.value.total.details.[N].dirty_out_switch
    boolean    Indicates whether to output abnormal data.
  data.value.total.details.[N].dirty_out_database
    string    Abnormal data output library.
  data.value.total.details.[N].dirty_out_prefix
    string    Prefix of an exception table.
  data.value.total.details.[N].dirty_out_suffix
    string    Suffix of an exception table.
  data.value.total.details.[N].tb_guid
    string    GUID of the physical table after the table is released.
  data.value.total.details.[N].code
    string    Code.
  data.value.total.details.[N].create_by
    string    Creator.
  data.value.total.details.[N].tenant_id
    string    Tenant ID.
  data.value.total.details.[N].description
    string    Description.
  data.value.total.details.[N].status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.total.details.[N].biz_type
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
  data.value.total.details.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.total.details.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.total.details.[N].db_name
    string    Indicates the database name.
  data.value.total.details.[N].dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.total.details.[N].queue_name
    string    Queue required for executing SQL statements through the DLI data connection. This parameter is mandatory when the data connection type is DLI.
  data.value.total.details.[N].schema
    string    Required by the DWS type.
  data.value.total.details.[N].l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.total.details.[N].l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.total.details.[N].l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.total.details.[N].l1_id
    string    Subject area group ID, which is a read-only string
  data.value.total.details.[N].l2_id
    string    Subject area ID. This parameter is read-only and does not need to be set during creation and update.
  data.value.total.details.[N].l3_id
    string    Business object ID, which is a read-only string
  data.value.total.details.[N].new_biz.id
    string    Field ID, which is a string
  data.value.total.details.[N].new_biz.biz_type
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
  data.value.total.details.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.total.details.[N].new_biz.biz_info
    string    Business object information.
  data.value.total.details.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.total.details.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.total.details.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.total.details.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.total.details.[N].physical_table
    string    Synchronization status.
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
  data.value.total.details.[N].dev_physical_table
    string    Synchronization status.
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
  data.value.total.details.[N].technical_asset
    string    Synchronization status.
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
  data.value.total.details.[N].business_asset
    string    Synchronization status.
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
  data.value.total.details.[N].meta_data_link
    string    Synchronization status.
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
  data.value.total.details.[N].data_quality
    string    Synchronization status.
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
  data.value.total.details.[N].dlf_task
    string    Synchronization status.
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
  data.value.total.details.[N].materialization
    string    Synchronization status.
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
  data.value.total.details.[N].publish_to_dlm
    string    Synchronization status.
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
  data.value.total.details.[N].summary_status
    string    Synchronization status.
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
  data.value.total.details.[N].standard_count
    string    Standard quantity, which is a read-only string
  data.value.total.details.[N].alias
    string    Alias
  data.value.total.details.[N].api_id
    string    API ID of the SDR table.
  data.value.total.details.[N].workspace_id
    string    Workspace ID
  data.value.total.details.[N].workspace_name
    string    Workspace name
  data.value.total.details.[N].dev_version
    string    Development environment version, which is a read-only string
  data.value.total.details.[N].prod_version
    string    Production environment version, which is a read-only string
  data.value.total.details.[N].dev_version_name
    string    Version name of the development environment, which is read-only
  data.value.total.details.[N].prod_version_name
    string    Version name of the production environment, which is read-only
  data.value.total.details.[N].env_type
    string    Type of the development and production environment.
    Options:
    - INVALID_TYPE: invalid environment
    - DEV_TYPE: development environment
    - PROD_TYPE: production environment
    - DEV_PROD_TYPE: development and production environment
  data.value.published.all_col_num
    string    Total number of fields, which is a string
  data.value.published.col_num
    string    Number of associated standard fields, which is a string
  data.value.published.coverage
    number    Standard coverage.
  data.value.published.details.[N].id
    string    L1 ID, which is a string
  data.value.published.details.[N].name
    string    L1 name.
  data.value.published.details.[N].tb_logic_guid
    string    GUID of the logical entity after the table is released.
  data.value.published.details.[N].quality_id
    string    Quality ID.
  data.value.published.details.[N].reversed
    boolean    Indicates whether it is reverse.
  data.value.published.details.[N].partition_conf
    string    Partition expression.
  data.value.published.details.[N].dirty_out_switch
    boolean    Indicates whether to output abnormal data.
  data.value.published.details.[N].dirty_out_database
    string    Abnormal data output library.
  data.value.published.details.[N].dirty_out_prefix
    string    Prefix of an exception table.
  data.value.published.details.[N].dirty_out_suffix
    string    Suffix of an exception table.
  data.value.published.details.[N].tb_guid
    string    GUID of the physical table after the table is released.
  data.value.published.details.[N].code
    string    Code.
  data.value.published.details.[N].create_by
    string    Creator.
  data.value.published.details.[N].tenant_id
    string    Tenant ID.
  data.value.published.details.[N].description
    string    Description.
  data.value.published.details.[N].status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.published.details.[N].biz_type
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
  data.value.published.details.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.published.details.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.published.details.[N].db_name
    string    Indicates the database name.
  data.value.published.details.[N].dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.published.details.[N].queue_name
    string    Queue required for executing SQL statements through the DLI data connection. This parameter is mandatory when the data connection type is DLI.
  data.value.published.details.[N].schema
    string    Required by the DWS type.
  data.value.published.details.[N].l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.published.details.[N].l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.published.details.[N].l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.published.details.[N].l1_id
    string    Subject area group ID, which is a read-only string
  data.value.published.details.[N].l2_id
    string    Subject area ID. This parameter is read-only and does not need to be set during creation and update.
  data.value.published.details.[N].l3_id
    string    Business object ID, which is a read-only string
  data.value.published.details.[N].new_biz.id
    string    Field ID, which is a string
  data.value.published.details.[N].new_biz.biz_type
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
  data.value.published.details.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.published.details.[N].new_biz.biz_info
    string    Business object information.
  data.value.published.details.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.published.details.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.published.details.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.published.details.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.published.details.[N].physical_table
    string    Synchronization status.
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
  data.value.published.details.[N].dev_physical_table
    string    Synchronization status.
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
  data.value.published.details.[N].technical_asset
    string    Synchronization status.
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
  data.value.published.details.[N].business_asset
    string    Synchronization status.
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
  data.value.published.details.[N].meta_data_link
    string    Synchronization status.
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
  data.value.published.details.[N].data_quality
    string    Synchronization status.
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
  data.value.published.details.[N].dlf_task
    string    Synchronization status.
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
  data.value.published.details.[N].materialization
    string    Synchronization status.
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
  data.value.published.details.[N].publish_to_dlm
    string    Synchronization status.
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
  data.value.published.details.[N].summary_status
    string    Synchronization status.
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
  data.value.published.details.[N].standard_count
    string    Standard quantity, which is a read-only string
  data.value.published.details.[N].alias
    string    Alias
  data.value.published.details.[N].api_id
    string    API ID of the SDR table.
  data.value.published.details.[N].workspace_id
    string    Workspace ID
  data.value.published.details.[N].workspace_name
    string    Workspace name
  data.value.published.details.[N].dev_version
    string    Development environment version, which is a read-only string
  data.value.published.details.[N].prod_version
    string    Production environment version, which is a read-only string
  data.value.published.details.[N].dev_version_name
    string    Version name of the development environment, which is read-only
  data.value.published.details.[N].prod_version_name
    string    Version name of the production environment, which is read-only
  data.value.published.details.[N].env_type
    string    Type of the development and production environment.
    Options:
    - INVALID_TYPE: invalid environment
    - DEV_TYPE: development environment
    - PROD_TYPE: production environment
    - DEV_PROD_TYPE: development and production environment
  data.value.sync_total.success
    string    Number of synchronized data records, which is a string
  data.value.sync_total.failed
    string    Number of failures, which is a string
  data.value.sync_total.running
    string    Number of data records being synchronized, which is a string
  data.value.sync_total.other
    string    Number of unsynchronized data records, which is a string
  data.value.physical_table.success
    string    Number of synchronized data records, which is a string
  data.value.physical_table.failed
    string    Number of failures, which is a string
  data.value.physical_table.running
    string    Number of data records being synchronized, which is a string
  data.value.physical_table.other
    string    Number of unsynchronized data records, which is a string
  data.value.technical_asset.success
    string    Number of synchronized data records, which is a string
  data.value.technical_asset.failed
    string    Number of failures, which is a string
  data.value.technical_asset.running
    string    Number of data records being synchronized, which is a string
  data.value.technical_asset.other
    string    Number of unsynchronized data records, which is a string
  data.value.business_asset.success
    string    Number of synchronized data records, which is a string
  data.value.business_asset.failed
    string    Number of failures, which is a string
  data.value.business_asset.running
    string    Number of data records being synchronized, which is a string
  data.value.business_asset.other
    string    Number of unsynchronized data records, which is a string
  data.value.meta_data_link.success
    string    Number of synchronized data records, which is a string
  data.value.meta_data_link.failed
    string    Number of failures, which is a string
  data.value.meta_data_link.running
    string    Number of data records being synchronized, which is a string
  data.value.meta_data_link.other
    string    Number of unsynchronized data records, which is a string
  data.value.data_quality.success
    string    Number of synchronized data records, which is a string
  data.value.data_quality.failed
    string    Number of failures, which is a string
  data.value.data_quality.running
    string    Number of data records being synchronized, which is a string
  data.value.data_quality.other
    string    Number of unsynchronized data records, which is a string
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": {
      "business_asset": {
        "failed": "string",
        "other": "string",
        "running": "string",
        "success": "string"
      },
      "data_quality": {
        "failed": "string",
        "other": "string",
        "running": "string",
        "success": "string"
      },
      "meta_data_link": {
        "failed": "string",
        "other": "string",
        "running": "string",
        "success": "string"
      },
      "physical_table": {
        "failed": "string",
        "other": "string",
        "running": "string",
        "success": "string"
      },
      "published": {
        "all_col_num": "string",
        "col_num": "string",
        "coverage": 0,
        "details": [
          {
            "alias": "string",
            "api_id": "string",
            "biz_type": "TABLE_MODE",
            "business_asset": "CREATE_SUCCESS",
            "code": "string",
            "create_by": "string",
            "create_time": "string",
            "data_quality": "CREATE_SUCCESS",
            "db_name": "string",
            "description": "string",
            "dev_physical_table": "CREATE_SUCCESS",
            "dev_version": "string",
            "dev_version_name": "string",
            "dirty_out_database": "string",
            "dirty_out_prefix": "string",
            "dirty_out_suffix": "string",
            "dirty_out_switch": true,
            "dlf_task": "CREATE_SUCCESS",
            "dw_type": "MRS_HIVE",
            "env_type": "INVALID_TYPE",
            "id": "string",
            "l1": "Urban traffic",
            "l1_id": "string",
            "l2": "Trip Record",
            "l2_id": "873232716601204736",
            "l3": "stand_stroke",
            "l3_id": "string",
            "materialization": "CREATE_SUCCESS",
            "meta_data_link": "CREATE_SUCCESS",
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
            "partition_conf": "string",
            "physical_table": "CREATE_SUCCESS",
            "prod_version": "string",
            "prod_version_name": "string",
            "publish_to_dlm": "CREATE_SUCCESS",
            "quality_id": "string",
            "queue_name": "string",
            "reversed": true,
            "schema": "string",
            "standard_count": "string",
            "status": "PUBLISHED",
            "summary_status": "CREATE_SUCCESS",
            "tb_guid": "string",
            "tb_logic_guid": "string",
            "technical_asset": "CREATE_SUCCESS",
            "tenant_id": "string",
            "update_time": "string",
            "workspace_id": "string",
            "workspace_name": "string"
          }
        ]
      },
      "sync_total": {
        "failed": "string",
        "other": "string",
        "running": "string",
        "success": "string"
      },
      "technical_asset": {
        "failed": "string",
        "other": "string",
        "running": "string",
        "success": "string"
      },
      "total": {
        "all_col_num": "string",
        "col_num": "string",
        "coverage": 0,
        "details": [
          {
            "alias": "string",
            "api_id": "string",
            "biz_type": "TABLE_MODE",
            "business_asset": "CREATE_SUCCESS",
            "code": "string",
            "create_by": "string",
            "create_time": "string",
            "data_quality": "CREATE_SUCCESS",
            "db_name": "string",
            "description": "string",
            "dev_physical_table": "CREATE_SUCCESS",
            "dev_version": "string",
            "dev_version_name": "string",
            "dirty_out_database": "string",
            "dirty_out_prefix": "string",
            "dirty_out_suffix": "string",
            "dirty_out_switch": true,
            "dlf_task": "CREATE_SUCCESS",
            "dw_type": "MRS_HIVE",
            "env_type": "INVALID_TYPE",
            "id": "string",
            "l1": "Urban traffic",
            "l1_id": "string",
            "l2": "Trip Record",
            "l2_id": "873232716601204736",
            "l3": "stand_stroke",
            "l3_id": "string",
            "materialization": "CREATE_SUCCESS",
            "meta_data_link": "CREATE_SUCCESS",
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
            "partition_conf": "string",
            "physical_table": "CREATE_SUCCESS",
            "prod_version": "string",
            "prod_version_name": "string",
            "publish_to_dlm": "CREATE_SUCCESS",
            "quality_id": "string",
            "queue_name": "string",
            "reversed": true,
            "schema": "string",
            "standard_count": "string",
            "status": "PUBLISHED",
            "summary_status": "CREATE_SUCCESS",
            "tb_guid": "string",
            "tb_logic_guid": "string",
            "technical_asset": "CREATE_SUCCESS",
            "tenant_id": "string",
            "update_time": "string",
            "workspace_id": "string",
            "workspace_name": "string"
          }
        ]
      }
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
