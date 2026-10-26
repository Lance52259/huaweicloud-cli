# ListAggregationLogicTables

You can search for summary tables by Chinese and English names, creator, reviewer, status, and modification time. Fuzzy search is supported.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/design/aggregation-logic-tables`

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
  --approver
    optional    string    query    Query by reviewer.
  --auto_generate
    optional    boolean    query    Automatically Generated or Not
  --begin_time
    optional    string    query    Left boundary of time filtering. This parameter is used together with end_time. Only time range filtering is supported. Unilateral filtering is invalid. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --biz_catalog_id
    optional    string    query    ID of the service catalog to which the belongs.
  --create_by
    optional    string    query    Query by creator.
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
  --owner
    optional    string    query    Query by owner.
  --status
    optional    string    query    Specifies the service status.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be approved
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be approved
    - OFFLINE: offline
    - REJECT: rejected
  --sync_key
    optional    array<string>    query    Defines the enumeration of synchronization task types.
    Options:
    - BUSINESS_ASSET: synchronizes service assets.
    - DATA_QUALITY: Create a quality job.
    - TECHNICAL_ASSET: synchronizes technology assets.
    - META_DATA_LINK: asset association
    - PHYSICAL_TABLE: Create a table (production environment).
    - DEV_PHYSICAL_TABLE: Create a table in the development environment.
    - DLF_TASK: creates a data development job.
    - MATERIALIZATION: Data is stored in the database (code table).
    - PUBLISH_TO_DLM: publishes data service APIs.
    - SUMMARY_STATUS: overall status
  --sync_status
    optional    string    query    Defines the enumeration of the synchronization status.
    Options:
    - RUNNING: synchronizing
    - NO_NEED: not synchronized
    - SUMMARY_SUCCESS: overall success
    - SUMMARY_FAILED: overall failure
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListAggregationLogicTables --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListAggregationLogicTables --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "approver": "value",
    "auto_generate": true,
    "begin_time": "value",
    "biz_catalog_id": "value",
    "create_by": "value",
    "end_time": "value",
    "l3_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "owner": "value",
    "status": "value",
    "sync_key": [
      "value1"
    ],
    "sync_status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListAggregationLogicTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.records.[N].id
    string    Unique system ID of the summary table, which is a string. This parameter is mandatory when you update an SDR table and is not required when you create an SDR table.
  data.value.records.[N].tb_name
    string    Specifies the English name of the SDR table, which corresponds to the actual physical table name.
  data.value.records.[N].tb_logic_name
    string    Chinese name of the summary table, which is used for display.
  data.value.records.[N].l1_id
    string    Subject area group ID, which is a string. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].l2_id
    string    Subject area ID. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].l3_id
    string    ID of the subject to which the summary table belongs, which is a string. This parameter is mandatory.
  data.value.records.[N].description
    string    Description of the summary table.
  data.value.records.[N].owner
    string    Asset owner of the summary table.
  data.value.records.[N].secret_type
    string    Confidentiality type.
    Options:
    - PUBLIC: public
    - SECRET: secret
    - CONFIDENTIAL: confidential
    - SUPER_SECRET: top secret
  data.value.records.[N].apply_bg
    string    Applicable to bg.
  data.value.records.[N].create_by
    string    Creator of the summary table. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].queue_name
    string    Queue required for executing SQL statements through the DLI data connection. This parameter is mandatory when the data connection type is DLI.
  data.value.records.[N].dw_id
    string    ID of the data connection where the SDR table is located. The value is a 32-digit hexadecimal number.
  data.value.records.[N].db_name
    string    Name of the database where the summary table is located.
  data.value.records.[N].tb_id
    string    Specifies the ID of the table created by the summary table. It is an internal service ID and is read-only. You do not need to set this parameter when creating or updating a table.
  data.value.records.[N].schema
    string    Specifies the name of the schema where the SDR table is located. This parameter is mandatory for DWS.
  data.value.records.[N].dw_name
    string    Data connection name. This parameter is read-only and does not need to be set when you create or update a data connection.
  data.value.records.[N].status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].tb_guid
    string    GUID of the created data catalog technology asset after the table is released. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].tb_logic_guid
    string    GUID of the created data catalog service asset after the table is released. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.records.[N].l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.records.[N].l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].create_time
    string    Specifies the creation time. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].update_time
    string    Specifies the update time. This parameter is read-only and does not need to be set during creation and update.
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
  data.value.records.[N].dimension_group
    string    Granularity ID.
  data.value.records.[N].group_name
    string    Granularity name, which is read-only.
  data.value.records.[N].group_code
    string    Granularity code, which is read-only.
  data.value.records.[N].time_period.id
    string    ID, which is a string
  data.value.records.[N].time_period.aggregation_logic_table_id
    string    ID of the summary table, which is a string
  data.value.records.[N].time_period.ordinal
    integer    Sequence number.
  data.value.records.[N].time_period.name_en
    string    Field name.
  data.value.records.[N].time_period.name_ch
    string    Service attribute.
  data.value.records.[N].time_period.attribute_type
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
  data.value.records.[N].time_period.is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].time_period.is_partition_key
    boolean    Indicates whether the key is a partition key.
  data.value.records.[N].time_period.secrecy_levels.[N].id
    string    Security level ID, which is a string
  data.value.records.[N].time_period.secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].time_period.secrecy_levels.[N].name
    string    Confidentiality name.
  data.value.records.[N].time_period.secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].time_period.secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].time_period.secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].time_period.secrecy_levels.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].time_period.secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].time_period.secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].time_period.secrecy_levels.[N].new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].time_period.secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].time_period.secrecy_levels.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].time_period.secrecy_levels.[N].new_biz.biz_info
    string    Business object information.
  data.value.records.[N].time_period.secrecy_levels.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].time_period.secrecy_levels.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].time_period.secrecy_levels.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].time_period.secrecy_levels.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].time_period.not_null
    boolean    Indicates whether the value is empty.
  data.value.records.[N].time_period.description
    string    Description.
  data.value.records.[N].time_period.data_type
    string    Field type
  data.value.records.[N].time_period.domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].time_period.data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].time_period.ref_id
    string    ID of the object associated with the attribute.
  data.value.records.[N].time_period.ref_name_ch
    string    Chinese name of the object associated with the attribute.
  data.value.records.[N].time_period.ref_name_en
    string    English name of the object associated with the attribute.
  data.value.records.[N].time_period.stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.records.[N].time_period.stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.records.[N].time_period.quality_infos.[N].id
    string    ID, which is a string
  data.value.records.[N].time_period.quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.records.[N].time_period.quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.records.[N].time_period.quality_infos.[N].biz_type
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
  data.value.records.[N].time_period.quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.records.[N].time_period.quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.records.[N].time_period.quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.records.[N].time_period.quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.records.[N].time_period.quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.records.[N].time_period.quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.records.[N].time_period.quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.records.[N].time_period.quality_infos.[N].result_description
    string    Result description.
  data.value.records.[N].time_period.quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].time_period.quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].time_period.quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].time_period.quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].time_period.alias
    string    Alias
  data.value.records.[N].table_attributes.[N].id
    string    ID, which is a string
  data.value.records.[N].table_attributes.[N].aggregation_logic_table_id
    string    ID of the summary table, which is a string
  data.value.records.[N].table_attributes.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].table_attributes.[N].name_en
    string    Field name.
  data.value.records.[N].table_attributes.[N].name_ch
    string    Service attribute.
  data.value.records.[N].table_attributes.[N].attribute_type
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
  data.value.records.[N].table_attributes.[N].is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].table_attributes.[N].is_partition_key
    boolean    Indicates whether the key is a partition key.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].id
    string    Security level ID, which is a string
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].name
    string    Confidentiality name.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].new_biz.biz_info
    string    Business object information.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].not_null
    boolean    Indicates whether the value is empty.
  data.value.records.[N].table_attributes.[N].description
    string    Description.
  data.value.records.[N].table_attributes.[N].data_type
    string    Field type
  data.value.records.[N].table_attributes.[N].domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].table_attributes.[N].data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].table_attributes.[N].ref_id
    string    ID of the object associated with the attribute.
  data.value.records.[N].table_attributes.[N].ref_name_ch
    string    Chinese name of the object associated with the attribute.
  data.value.records.[N].table_attributes.[N].ref_name_en
    string    English name of the object associated with the attribute.
  data.value.records.[N].table_attributes.[N].stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.records.[N].table_attributes.[N].stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.records.[N].table_attributes.[N].quality_infos.[N].id
    string    ID, which is a string
  data.value.records.[N].table_attributes.[N].quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.records.[N].table_attributes.[N].quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.records.[N].table_attributes.[N].quality_infos.[N].biz_type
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
  data.value.records.[N].table_attributes.[N].quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.records.[N].table_attributes.[N].quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.records.[N].table_attributes.[N].quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.records.[N].table_attributes.[N].quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.records.[N].table_attributes.[N].quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.records.[N].table_attributes.[N].quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.records.[N].table_attributes.[N].quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.records.[N].table_attributes.[N].quality_infos.[N].result_description
    string    Result description.
  data.value.records.[N].table_attributes.[N].quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].table_attributes.[N].quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].table_attributes.[N].quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].alias
    string    Alias
  data.value.records.[N].physical_table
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
  data.value.records.[N].dev_physical_table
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
  data.value.records.[N].technical_asset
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
  data.value.records.[N].business_asset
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
  data.value.records.[N].meta_data_link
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
  data.value.records.[N].data_quality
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
  data.value.records.[N].dlf_task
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
  data.value.records.[N].publish_to_dlm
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
  data.value.records.[N].summary_status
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
  data.value.records.[N].distribute
    string    DISTRIBUTE BY [HASH(column)|REPLICATION].
    Options:
    - HASH: Hashes specified columns and distributes data to specified DNs through mapping.
    - REPLICATION: Each row in the table exists on all DNs, that is, each DN has complete table data.
  data.value.records.[N].distribute_column
    string    DISTRIBUTE BY HASH column.
  data.value.records.[N].compression
    string    DWS data compression level. The column compression level is no/low/middle/high, and the row compression level is no/yes.
    Options:
    - NO: no compression
    - YES: indicates that the file is compressed.
    - LOW: low-level compression
    - MIDDLE: medium-level compression
    - HIGH: high-level compression
  data.value.records.[N].obs_location
    string    Path of the foreign table.
  data.value.records.[N].pre_combine_field
    string    Version field.
  data.value.records.[N].table_type
    string    Table type
  data.value.records.[N].dlf_task_id
    string    ID of a DLF job.
  data.value.records.[N].quality_id
    string    Quality ID, which is a string
  data.value.records.[N].reversed
    boolean    Indicates whether the operation is reverse. This parameter is read-only.
  data.value.records.[N].table_version
    integer    If this parameter is set to 2, the summary table is generated and read-only.
  data.value.records.[N].partition_conf
    string    Partition expression.
  data.value.records.[N].dirty_out_switch
    boolean    Indicates whether to output abnormal data.
  data.value.records.[N].dirty_out_database
    string    Abnormal data output library.
  data.value.records.[N].dirty_out_prefix
    string    Prefix of an exception table.
  data.value.records.[N].dirty_out_suffix
    string    Suffix of an exception table.
  data.value.records.[N].alias
    string    Alias
  data.value.records.[N].configs
    string    Other configurations.
  data.value.records.[N].self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].api_id
    string    API ID
  data.value.records.[N].sql
    string    SQL statement bound to the SDR table.
  data.value.records.[N].dev_version
    string    Development environment version, which is a read-only string
  data.value.records.[N].prod_version
    string    Production environment version, which is a read-only string
  data.value.records.[N].dev_version_name
    string    Version name of the development environment, which is read-only
  data.value.records.[N].prod_version_name
    string    Version name of the production environment, which is read-only
  data.value.records.[N].env_type
    string    Type of the development and production environment.
    Options:
    - INVALID_TYPE: invalid environment
    - DEV_TYPE: development environment
    - PROD_TYPE: production environment
    - DEV_PROD_TYPE: development and production environment
  data.value.records.[N].model_id
    string    Model ID
  data.value.records.[N].model.id
    string    ID, which is a string
  data.value.records.[N].model.name
    string    Name of the workspace.
  data.value.records.[N].model.description
    string    Description.
  data.value.records.[N].model.is_physical
    boolean    Indicates whether a table is a physical table.
  data.value.records.[N].model.frequent
    boolean    Indicates whether it is commonly used.
  data.value.records.[N].model.top
    boolean    Hierarchical governance.
  data.value.records.[N].model.level
    string    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  data.value.records.[N].model.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.records.[N].model.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].model.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].model.create_by
    string    Creator.
  data.value.records.[N].model.update_by
    string    Person who updates the information.
  data.value.records.[N].model.type
    string    Defines the workspace type enumeration.
    Options:
    - THIRD_NF: relational modeling
    - DIMENSION: dimensional modeling
  data.value.records.[N].model.biz_catalog_ids
    string    {"l1Ids":[],"l2Ids":[],"l3Ids":[]}: ID list of associated service catalogs.
  data.value.records.[N].model.databases.[N]
    array<string>    Array of database names.
  data.value.records.[N].model.table_model_prefix
    string    Model verification prefix. The value contains a maximum of 100 characters, including digits, letters, and underscores (_), and starts with a letter.
  data.value.total
    integer    Total number of records that meet the search criteria.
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
