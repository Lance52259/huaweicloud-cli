# ListFactLogicTables

Search for fact table information by Chinese and English names, creator, reviewer, status, and modification time.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/design/fact-logic-tables`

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

Run `hcloud DataArtsStudio ListFactLogicTables --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListFactLogicTables --skeleton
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
hcloud DataArtsStudio ListFactLogicTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.total
    integer    Total number.
  data.value.records.[N].id
    string    Fact table ID, which is a string
  data.value.records.[N].tb_name
    string    Specifies the name of the table.
  data.value.records.[N].tb_logic_name
    string    Name of a logical entity.
  data.value.records.[N].l1_id
    string    Subject area group ID, which is a read-only string
  data.value.records.[N].l2_id
    string    Subject area ID. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].l3_id
    string    Business object GUID, which is a string
  data.value.records.[N].description
    string    Description.
  data.value.records.[N].dw_name
    string    Data connection name. This parameter is read-only and does not need to be set when you create or update a data connection.
  data.value.records.[N].owner
    string    Asset owner.
  data.value.records.[N].create_by
    string    Creator.
  data.value.records.[N].queue_name
    string    Queue required for executing SQL statements through the DLI data connection. This parameter is mandatory when the data connection type is DLI.
  data.value.records.[N].dw_id
    string    Data connection ID.
  data.value.records.[N].db_name
    string    Database name.
  data.value.records.[N].tb_id
    string    Data table ID. This parameter is read-only.
  data.value.records.[N].dim_table_ids.[N]
    array<string>    ID of the associated dimension table. This parameter is read-only.
  data.value.records.[N].reversed
    boolean    Indicates whether it is reverse.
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
  data.value.records.[N].schema
    string    Required by the DWS type.
  data.value.records.[N].distribute
    string    DISTRIBUTE BY [HASH(column)|REPLICATION].
    Options:
    - HASH: Hashes specified columns and distributes data to specified DNs through mapping.
    - REPLICATION: Each row in the table exists on all DNs, that is, each DN has complete table data.
  data.value.records.[N].distribute_column
    string    DISTRIBUTE BY HASH column.
  data.value.records.[N].table_type
    string    Table type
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
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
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
  data.value.records.[N].dimensions.[N].id
    string    ID, which is a string
  data.value.records.[N].dimensions.[N].fact_logic_table_id
    string    Fact table ID, which is a read-only string
  data.value.records.[N].dimensions.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].dimensions.[N].dimension_id
    string    Dimension ID, which is a string
  data.value.records.[N].dimensions.[N].dimension_attr_id
    string    Dimension attribute ID, which is a string
  data.value.records.[N].dimensions.[N].role
    string    Dimension role.
  data.value.records.[N].dimensions.[N].dimension.id
    string    ID string (It is read-only for creation and mandatory for update.)
  data.value.records.[N].dimensions.[N].dimension.name_en
    string    Dimension name in English
  data.value.records.[N].dimensions.[N].dimension.dimension_type
    string    Dimension type (The dimension type can be changed from a common dimension to a hierarchical dimension during an update, and cannot be changed in other scenarios.)
    Enumerated values:
      - **COMMON**: common dimension
      - **LOOKUP**: lookup table dimension
      - **HIERARCHIES**: hierarchical dimension
  data.value.records.[N].dimensions.[N].dimension.name_ch
    string    Dimension name
  data.value.records.[N].dimensions.[N].dimension.description
    string    Description.
  data.value.records.[N].dimensions.[N].dimension.create_by
    string    Creator.
  data.value.records.[N].dimensions.[N].dimension.update_by
    string    Person who updates the information.
  data.value.records.[N].dimensions.[N].dimension.code_table_id
    string    Referenced lookup table ID (mandatory for creating or updating a lookup table dimension). The value is a string.
  data.value.records.[N].dimensions.[N].dimension.code_table.id
    string    Lookup table ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.code_table.name_en
    string    Table name, in English.
  data.value.records.[N].dimensions.[N].dimension.code_table.name_ch
    string    Table name, in Chinese.
  data.value.records.[N].dimensions.[N].dimension.code_table.tb_version
    integer    Table version.
  data.value.records.[N].dimensions.[N].dimension.code_table.directory_id
    string    Directory ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.code_table.directory_path
    string    Directory tree.
  data.value.records.[N].dimensions.[N].dimension.code_table.description
    string    Description.
  data.value.records.[N].dimensions.[N].dimension.code_table.create_by
    string    Creator.
  data.value.records.[N].dimensions.[N].dimension.code_table.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].dimensions.[N].dimension.code_table.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.code_table.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.id
    string    Application ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.tenant_id
    string    Project ID. For details about how to obtain the project ID, see the API path parameter project_id.
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.name_ch
    string    Chinese name of a service.
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.name_en
    string    English name of a service.
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.biz_id
    string    Business ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.biz_type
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
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.biz_info
    string    Serialized service details. The type is string.
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.biz_info_obj
    object    Service details. The type is object.
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.biz_version
    integer    Service version.
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.biz_status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.approval_status
    string    Service approval status. This parameter is read-only.
    Options:
    - DEVELOPING: being reviewed
    - APPROVED: approved
    - REJECT: rejected
    - WITHDREW: approval cancellation
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.approval_type
    string    Service review type.
    Options:
    - PUBLISH: released
    - OFFLINE: offline
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.submit_time
    string    Submitted At
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.create_by
    string    Creator.
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.approval_time
    string    Review time.
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.approver
    string    Reviewer.
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.email
    string    Email address of the reviewer.
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.msg
    string    Review information.
  data.value.records.[N].dimensions.[N].dimension.code_table.approval_info.directory_path
    string    Directory tree.
  data.value.records.[N].dimensions.[N].dimension.code_table.new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.code_table.new_biz.biz_type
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
  data.value.records.[N].dimensions.[N].dimension.code_table.new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.code_table.new_biz.biz_info
    string    Business object information.
  data.value.records.[N].dimensions.[N].dimension.code_table.new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].dimensions.[N].dimension.code_table.new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].dimensions.[N].dimension.code_table.new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.code_table.new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.code_table.code_table_fields.[N].id
    string    Lookup table field ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.code_table.code_table_fields.[N].code_table_id
    string    ID of the lookup table (mandatory for update), which is a string
  data.value.records.[N].dimensions.[N].dimension.code_table.code_table_fields.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].dimensions.[N].dimension.code_table.code_table_fields.[N].name_en
    string    Field name, in English.
  data.value.records.[N].dimensions.[N].dimension.code_table.code_table_fields.[N].name_ch
    string    Field name, in Chinese.
  data.value.records.[N].dimensions.[N].dimension.code_table.code_table_fields.[N].description
    string    Description.
  data.value.records.[N].dimensions.[N].dimension.code_table.code_table_fields.[N].data_type
    string    Field type
  data.value.records.[N].dimensions.[N].dimension.code_table.code_table_fields.[N].domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].dimensions.[N].dimension.code_table.code_table_fields.[N].data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].dimensions.[N].dimension.code_table.code_table_fields.[N].is_unique_key
    boolean    Whether the field is unique.
  data.value.records.[N].dimensions.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].id
    string    Lookup table field ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].fd_id
    string    Attribute ID of the lookup table, which is a string
  data.value.records.[N].dimensions.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].fd_value
    string    Code list attribute value.
  data.value.records.[N].dimensions.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].dimensions.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].description
    string    Description.
  data.value.records.[N].dimensions.[N].dimension.code_table.code_table_fields.[N].count_field_values
    integer    Total number of lookup table attribute values.
  data.value.records.[N].dimensions.[N].dimension.l1_id
    string    Subject area group ID, which is a read-only string
  data.value.records.[N].dimensions.[N].dimension.l2_id
    string    Subject area ID. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].dimensions.[N].dimension.l3_id
    string    Business object ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].id
    string    ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].name
    string    Level name.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].id
    string    ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].hierarchies_id
    string    Level ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr_id
    string    Attribute ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].level
    integer    Indicates the layer.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr_name_en
    string    Referenced attribute code.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr_name_ch
    string    Referenced attribute name, which is read-only.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attr_ids.[N]
    array<string>    Details attribute ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attr_name_ens.[N]
    array<string>    Details attribute in English.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attr_name_chs.[N]
    array<string>    Details attribute in Chinese, which is read-only.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.id
    string    ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.dimension_id
    string    Dimension ID, which is a read-only string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.code_table_field_id
    string    Lookup table attribute ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.name_en
    string    Field name.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.name_ch
    string    Service attribute.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.description
    string    Description.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.create_by
    string    Creator.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.data_type
    string    Field type
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.is_biz_primary
    boolean    Indicates whether it is a service primary key.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.is_partition_key
    boolean    Indicates whether to partition.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.ordinal
    integer    Sequence number.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.not_null
    boolean    Indicates whether the value is empty.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].id
    string    ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].biz_type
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
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].result_description
    string    Result description.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].id
    string    Security level ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].name
    string    Confidentiality name.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_info
    string    Business object information.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.alias
    string    Alias
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].id
    string    ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].dimension_id
    string    Dimension ID, which is a read-only string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].code_table_field_id
    string    Lookup table attribute ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].name_en
    string    Field name.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].name_ch
    string    Service attribute.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].description
    string    Description.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].create_by
    string    Creator.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].data_type
    string    Field type
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].is_biz_primary
    boolean    Indicates whether it is a service primary key.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].is_partition_key
    boolean    Indicates whether to partition.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].not_null
    boolean    Indicates whether the value is empty.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].id
    string    ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].biz_type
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
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].result_description
    string    Result description.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].id
    string    Security level ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].name
    string    Confidentiality name.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_info
    string    Business object information.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].alias
    string    Alias
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].create_by
    string    Creator.
  data.value.records.[N].dimensions.[N].dimension.hierarchies.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].dimensions.[N].dimension.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].dimensions.[N].dimension.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.approval_info.id
    string    Application ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.approval_info.tenant_id
    string    Project ID. For details about how to obtain the project ID, see the API path parameter project_id.
  data.value.records.[N].dimensions.[N].dimension.approval_info.name_ch
    string    Chinese name of a service.
  data.value.records.[N].dimensions.[N].dimension.approval_info.name_en
    string    English name of a service.
  data.value.records.[N].dimensions.[N].dimension.approval_info.biz_id
    string    Business ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.approval_info.biz_type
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
  data.value.records.[N].dimensions.[N].dimension.approval_info.biz_info
    string    Serialized service details. The type is string.
  data.value.records.[N].dimensions.[N].dimension.approval_info.biz_info_obj
    object    Service details. The type is object.
  data.value.records.[N].dimensions.[N].dimension.approval_info.biz_version
    integer    Service version.
  data.value.records.[N].dimensions.[N].dimension.approval_info.biz_status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].dimensions.[N].dimension.approval_info.approval_status
    string    Service approval status. This parameter is read-only.
    Options:
    - DEVELOPING: being reviewed
    - APPROVED: approved
    - REJECT: rejected
    - WITHDREW: approval cancellation
  data.value.records.[N].dimensions.[N].dimension.approval_info.approval_type
    string    Service review type.
    Options:
    - PUBLISH: released
    - OFFLINE: offline
  data.value.records.[N].dimensions.[N].dimension.approval_info.submit_time
    string    Submitted At
  data.value.records.[N].dimensions.[N].dimension.approval_info.create_by
    string    Creator.
  data.value.records.[N].dimensions.[N].dimension.approval_info.l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.records.[N].dimensions.[N].dimension.approval_info.l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].dimensions.[N].dimension.approval_info.l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].dimensions.[N].dimension.approval_info.approval_time
    string    Review time.
  data.value.records.[N].dimensions.[N].dimension.approval_info.approver
    string    Reviewer.
  data.value.records.[N].dimensions.[N].dimension.approval_info.email
    string    Email address of the reviewer.
  data.value.records.[N].dimensions.[N].dimension.approval_info.msg
    string    Review information.
  data.value.records.[N].dimensions.[N].dimension.approval_info.directory_path
    string    Directory tree.
  data.value.records.[N].dimensions.[N].dimension.new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.new_biz.biz_type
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
  data.value.records.[N].dimensions.[N].dimension.new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.new_biz.biz_info
    string    Business object information.
  data.value.records.[N].dimensions.[N].dimension.new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].dimensions.[N].dimension.new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].dimensions.[N].dimension.new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.records.[N].dimensions.[N].dimension.l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].dimensions.[N].dimension.l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].id
    string    ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].dimension_id
    string    Dimension ID, which is a read-only string
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].code_table_field_id
    string    Lookup table attribute ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].name_en
    string    Field name.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].name_ch
    string    Service attribute.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].description
    string    Description.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].create_by
    string    Creator.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].data_type
    string    Field type
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].is_biz_primary
    boolean    Indicates whether it is a service primary key.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].is_partition_key
    boolean    Indicates whether to partition.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].not_null
    boolean    Indicates whether the value is empty.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].quality_infos.[N].id
    string    ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].quality_infos.[N].biz_type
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
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].quality_infos.[N].result_description
    string    Result description.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].secrecy_levels.[N].id
    string    Security level ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].secrecy_levels.[N].name
    string    Confidentiality name.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].secrecy_levels.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.biz_info
    string    Business object information.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].alias
    string    Alias
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].dimensions.[N].dimension.attributes.[N].self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].id
    string    ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].name
    string    Name.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].description
    string    Description.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].target_table_id
    string    Destination table ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].src_model_id
    string    ID of the relational model for the source table. The value is a string.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].src_model_name
    string    Source model name.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].view_text
    string    Source of the collected view. The dws view is used reversely.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].target_table_name
    string    Name of the destination table.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].details.[N].id
    string    ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].details.[N].mapping_id
    string    Name.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].details.[N].target_attr_id
    string    ID of the destination attribute, which is a string
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].details.[N].target_attr_name
    string    Sort by destination field.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].details.[N].src_table_ids
    string    Source table ID.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].details.[N].src_table_names.[N]
    array<string>    Source table name array, which is read-only.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].details.[N].src_table_db_names.[N]
    array<string>    Database name array of the source table. This parameter is read-only.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].details.[N].src_table_model_ids.[N]
    array<string>    IDs of the relational models for the source tables. The value is a read-only string.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].details.[N].src_table_id_list.[N]
    array<string>    IDs of source tables. The value is a read-only string.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].details.[N].src_attr_ids
    string    ID of a field in the source table.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].details.[N].src_attr_names.[N]
    array<string>    Array of field names in the source table. This parameter is read-only.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].details.[N].src_attr_id_list.[N]
    array<string>    IDs of the source table attributes. The value is a read-only string.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].details.[N].remark
    string    Description.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].details.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].details.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].details.[N].create_by
    string    Creator.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].details.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].details.[N].target_attr
    object    Target attribute.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].source_tables.[N].table1_id
    string    Table 1 ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].source_tables.[N].table2_id
    string    Table 2 ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].source_tables.[N].table1_name
    string    Name of table 1.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].source_tables.[N].table2_name
    string    Name of table 2.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].source_tables.[N].join_type
    string    Association type.
    Options:
    - LEFT: left outer join
    - RIGHT: right outer join
    - INNER: inner join
    - FULL: full connection
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].source_tables.[N].join_fields.[N].field1_id
    string    Attribute 1 ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].source_tables.[N].join_fields.[N].field2_id
    string    Attribute 2 ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].source_tables.[N].join_fields.[N].field1_name
    string    Name of attribute 1.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].source_tables.[N].join_fields.[N].field2_name
    string    Name of attribute 2.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].source_fields.[N].target_field_id
    string    ID of the target field, which is a field in the current table. The ID is a string.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].source_fields.[N].target_field_name
    string    Target field code.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].source_fields.[N].field_ids
    string    Source field ID. Use commas (,) to separate multiple IDs.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].source_fields.[N].transform_expression
    string    Conversion expression.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].source_fields.[N].field_names.[N]
    array<string>    List of source field names.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].source_fields.[N].changed
    boolean    Indicates whether a field is changed.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].create_time
    string    Creation time. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].update_time
    string    Update time. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].create_by
    string    Creator.
  data.value.records.[N].dimensions.[N].dimension.mappings.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].dimensions.[N].dimension.datasource.id
    string    ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.datasource.biz_id
    string    Business object information, which is a string
  data.value.records.[N].dimensions.[N].dimension.datasource.biz_type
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
  data.value.records.[N].dimensions.[N].dimension.datasource.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.records.[N].dimensions.[N].dimension.datasource.dw_id
    string    Data connection ID.
  data.value.records.[N].dimensions.[N].dimension.datasource.dw_name
    string    Data connection name, which is read-only.
  data.value.records.[N].dimensions.[N].dimension.datasource.db_name
    string    Indicates the database name.
  data.value.records.[N].dimensions.[N].dimension.datasource.queue_name
    string    Queue required for executing SQL statements through the DLI data connection. This parameter is mandatory when the data connection type is DLI.
  data.value.records.[N].dimensions.[N].dimension.datasource.schema
    string    Required by the DWS type.
  data.value.records.[N].dimensions.[N].dimension.owner
    string    Asset owner, which is mandatory for creating or updating an asset
  data.value.records.[N].dimensions.[N].dimension.obs_location
    string    Foreign Table Path
  data.value.records.[N].dimensions.[N].dimension.table_type
    string    Table type
  data.value.records.[N].dimensions.[N].dimension.distribute
    string    DISTRIBUTE BY [HASH(column)|REPLICATION].
    Options:
    - HASH: Hashes specified columns and distributes data to specified DNs through mapping.
    - REPLICATION: Each row in the table exists on all DNs, that is, each DN has complete table data.
  data.value.records.[N].dimensions.[N].dimension.distribute_column
    string    DISTRIBUTE BY HASH column.
  data.value.records.[N].dimensions.[N].dimension.alias
    string    Alias
  data.value.records.[N].dimensions.[N].dimension.self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].dimensions.[N].dimension.self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].dimensions.[N].dimension.self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].dimensions.[N].dimension.self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].dimensions.[N].dimension.configs
    string    Other Configurations
  data.value.records.[N].dimensions.[N].dimension.dev_version
    string    Development environment version, which is a read-only string
  data.value.records.[N].dimensions.[N].dimension.prod_version
    string    Production environment version, which is a read-only string
  data.value.records.[N].dimensions.[N].dimension.dev_version_name
    string    Version name of the development environment, which is read-only
  data.value.records.[N].dimensions.[N].dimension.prod_version_name
    string    Version name of the production environment, which is read-only
  data.value.records.[N].dimensions.[N].dimension.env_type
    string    Type of the development and production environment.
    Options:
    - INVALID_TYPE: invalid environment
    - DEV_TYPE: development environment
    - PROD_TYPE: production environment
    - DEV_PROD_TYPE: development and production environment
  data.value.records.[N].dimensions.[N].dimension.model_id
    string    Model ID
  data.value.records.[N].dimensions.[N].dimension.model.id
    string    ID, which is a string
  data.value.records.[N].dimensions.[N].dimension.model.name
    string    Name of the workspace.
  data.value.records.[N].dimensions.[N].dimension.model.description
    string    Description.
  data.value.records.[N].dimensions.[N].dimension.model.is_physical
    boolean    Indicates whether a table is a physical table.
  data.value.records.[N].dimensions.[N].dimension.model.frequent
    boolean    Indicates whether it is commonly used.
  data.value.records.[N].dimensions.[N].dimension.model.top
    boolean    Hierarchical governance.
  data.value.records.[N].dimensions.[N].dimension.model.level
    string    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  data.value.records.[N].dimensions.[N].dimension.model.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.records.[N].dimensions.[N].dimension.model.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.model.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].dimension.model.create_by
    string    Creator.
  data.value.records.[N].dimensions.[N].dimension.model.update_by
    string    Person who updates the information.
  data.value.records.[N].dimensions.[N].dimension.model.type
    string    Defines the workspace type enumeration.
    Options:
    - THIRD_NF: relational modeling
    - DIMENSION: dimensional modeling
  data.value.records.[N].dimensions.[N].dimension.model.biz_catalog_ids
    string    {"l1Ids":[],"l2Ids":[],"l3Ids":[]}: ID list of associated service catalogs.
  data.value.records.[N].dimensions.[N].dimension.model.databases.[N]
    array<string>    Array of database names.
  data.value.records.[N].dimensions.[N].dimension.model.table_model_prefix
    string    Model verification prefix. The value contains a maximum of 100 characters, including digits, letters, and underscores (_), and starts with a letter.
  data.value.records.[N].dimensions.[N].is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].dimensions.[N].is_partition_key
    boolean    Indicates whether the key is a partition key.
  data.value.records.[N].dimensions.[N].is_foreign_key
    boolean    Indicates whether the key is a foreign key. This parameter is read-only.
  data.value.records.[N].dimensions.[N].secrecy_levels.[N].id
    string    ID of the security level associated with the attribute. The ID is a string.
  data.value.records.[N].dimensions.[N].secrecy_levels.[N].secrecyLevel_id
    string    Security level ID, which is a string
  data.value.records.[N].dimensions.[N].secrecy_levels.[N].secrecyLevel_name
    string    Security level name.
  data.value.records.[N].dimensions.[N].secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].dimensions.[N].secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].dimensions.[N].secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].dimensions.[N].secrecy_levels.[N].biz_id
    string    Business object ID, which is a string
  data.value.records.[N].dimensions.[N].secrecy_levels.[N].biz_type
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
  data.value.records.[N].dimensions.[N].secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].dimensions.[N].secrecy_levels.[N].update_by
    string    Updater.
  data.value.records.[N].dimensions.[N].secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].description
    string    Description.
  data.value.records.[N].dimensions.[N].data_type
    string    Field type
  data.value.records.[N].dimensions.[N].domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].dimensions.[N].data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].dimensions.[N].name_en
    string    English name of the user.
  data.value.records.[N].dimensions.[N].name_ch
    string    Chinese name.
  data.value.records.[N].dimensions.[N].not_null
    boolean    Indicates whether the value is empty.
  data.value.records.[N].dimensions.[N].attribute_type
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
  data.value.records.[N].dimensions.[N].stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.records.[N].dimensions.[N].stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.records.[N].dimensions.[N].quality_infos.[N].id
    string    ID, which is a string
  data.value.records.[N].dimensions.[N].quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.records.[N].dimensions.[N].quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.records.[N].dimensions.[N].quality_infos.[N].biz_type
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
  data.value.records.[N].dimensions.[N].quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.records.[N].dimensions.[N].quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.records.[N].dimensions.[N].quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.records.[N].dimensions.[N].quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.records.[N].dimensions.[N].quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.records.[N].dimensions.[N].quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.records.[N].dimensions.[N].quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.records.[N].dimensions.[N].quality_infos.[N].result_description
    string    Result description.
  data.value.records.[N].dimensions.[N].quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].dimensions.[N].quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].dimensions.[N].quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].dimensions.[N].alias
    string    Alias
  data.value.records.[N].dimensions.[N].self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].dimensions.[N].self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].dimensions.[N].self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].dimensions.[N].self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].attributes.[N].id
    string    ID, which is a string
  data.value.records.[N].attributes.[N].fact_logic_table_id
    string    Fact table ID, which is a read-only string
  data.value.records.[N].attributes.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].attributes.[N].dimension_id
    string    Dimension ID, which is a string
  data.value.records.[N].attributes.[N].dimension_attr_id
    string    Dimension attribute ID, which is a string
  data.value.records.[N].attributes.[N].role
    string    Dimension role.
  data.value.records.[N].attributes.[N].dimension.id
    string    ID string (It is read-only for creation and mandatory for update.)
  data.value.records.[N].attributes.[N].dimension.name_en
    string    Dimension name in English
  data.value.records.[N].attributes.[N].dimension.dimension_type
    string    Dimension type (The dimension type can be changed from a common dimension to a hierarchical dimension during an update, and cannot be changed in other scenarios.)
    Enumerated values:
      - **COMMON**: common dimension
      - **LOOKUP**: lookup table dimension
      - **HIERARCHIES**: hierarchical dimension
  data.value.records.[N].attributes.[N].dimension.name_ch
    string    Dimension name
  data.value.records.[N].attributes.[N].dimension.description
    string    Description.
  data.value.records.[N].attributes.[N].dimension.create_by
    string    Creator.
  data.value.records.[N].attributes.[N].dimension.update_by
    string    Person who updates the information.
  data.value.records.[N].attributes.[N].dimension.code_table_id
    string    Referenced lookup table ID (mandatory for creating or updating a lookup table dimension). The value is a string.
  data.value.records.[N].attributes.[N].dimension.code_table.id
    string    Lookup table ID, which is a string
  data.value.records.[N].attributes.[N].dimension.code_table.name_en
    string    Table name, in English.
  data.value.records.[N].attributes.[N].dimension.code_table.name_ch
    string    Table name, in Chinese.
  data.value.records.[N].attributes.[N].dimension.code_table.tb_version
    integer    Table version.
  data.value.records.[N].attributes.[N].dimension.code_table.directory_id
    string    Directory ID, which is a string
  data.value.records.[N].attributes.[N].dimension.code_table.directory_path
    string    Directory tree.
  data.value.records.[N].attributes.[N].dimension.code_table.description
    string    Description.
  data.value.records.[N].attributes.[N].dimension.code_table.create_by
    string    Creator.
  data.value.records.[N].attributes.[N].dimension.code_table.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].attributes.[N].dimension.code_table.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.code_table.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.id
    string    Application ID, which is a string
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.tenant_id
    string    Project ID. For details about how to obtain the project ID, see the API path parameter project_id.
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.name_ch
    string    Chinese name of a service.
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.name_en
    string    English name of a service.
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.biz_id
    string    Business ID, which is a string
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.biz_type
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
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.biz_info
    string    Serialized service details. The type is string.
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.biz_info_obj
    object    Service details. The type is object.
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.biz_version
    integer    Service version.
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.biz_status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.approval_status
    string    Service approval status. This parameter is read-only.
    Options:
    - DEVELOPING: being reviewed
    - APPROVED: approved
    - REJECT: rejected
    - WITHDREW: approval cancellation
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.approval_type
    string    Service review type.
    Options:
    - PUBLISH: released
    - OFFLINE: offline
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.submit_time
    string    Submitted At
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.create_by
    string    Creator.
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.approval_time
    string    Review time.
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.approver
    string    Reviewer.
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.email
    string    Email address of the reviewer.
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.msg
    string    Review information.
  data.value.records.[N].attributes.[N].dimension.code_table.approval_info.directory_path
    string    Directory tree.
  data.value.records.[N].attributes.[N].dimension.code_table.new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].attributes.[N].dimension.code_table.new_biz.biz_type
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
  data.value.records.[N].attributes.[N].dimension.code_table.new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].attributes.[N].dimension.code_table.new_biz.biz_info
    string    Business object information.
  data.value.records.[N].attributes.[N].dimension.code_table.new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].attributes.[N].dimension.code_table.new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].attributes.[N].dimension.code_table.new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.code_table.new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.code_table.code_table_fields.[N].id
    string    Lookup table field ID, which is a string
  data.value.records.[N].attributes.[N].dimension.code_table.code_table_fields.[N].code_table_id
    string    ID of the lookup table (mandatory for update), which is a string
  data.value.records.[N].attributes.[N].dimension.code_table.code_table_fields.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].attributes.[N].dimension.code_table.code_table_fields.[N].name_en
    string    Field name, in English.
  data.value.records.[N].attributes.[N].dimension.code_table.code_table_fields.[N].name_ch
    string    Field name, in Chinese.
  data.value.records.[N].attributes.[N].dimension.code_table.code_table_fields.[N].description
    string    Description.
  data.value.records.[N].attributes.[N].dimension.code_table.code_table_fields.[N].data_type
    string    Field type
  data.value.records.[N].attributes.[N].dimension.code_table.code_table_fields.[N].domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].attributes.[N].dimension.code_table.code_table_fields.[N].data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].attributes.[N].dimension.code_table.code_table_fields.[N].is_unique_key
    boolean    Whether the field is unique.
  data.value.records.[N].attributes.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].id
    string    Lookup table field ID, which is a string
  data.value.records.[N].attributes.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].fd_id
    string    Attribute ID of the lookup table, which is a string
  data.value.records.[N].attributes.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].fd_value
    string    Code list attribute value.
  data.value.records.[N].attributes.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].attributes.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].description
    string    Description.
  data.value.records.[N].attributes.[N].dimension.code_table.code_table_fields.[N].count_field_values
    integer    Total number of lookup table attribute values.
  data.value.records.[N].attributes.[N].dimension.l1_id
    string    Subject area group ID, which is a read-only string
  data.value.records.[N].attributes.[N].dimension.l2_id
    string    Subject area ID. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].attributes.[N].dimension.l3_id
    string    Business object ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].id
    string    ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].name
    string    Level name.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].id
    string    ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].hierarchies_id
    string    Level ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr_id
    string    Attribute ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].level
    integer    Indicates the layer.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr_name_en
    string    Referenced attribute code.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr_name_ch
    string    Referenced attribute name, which is read-only.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attr_ids.[N]
    array<string>    Details attribute ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attr_name_ens.[N]
    array<string>    Details attribute in English.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attr_name_chs.[N]
    array<string>    Details attribute in Chinese, which is read-only.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.id
    string    ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.dimension_id
    string    Dimension ID, which is a read-only string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.code_table_field_id
    string    Lookup table attribute ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.name_en
    string    Field name.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.name_ch
    string    Service attribute.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.description
    string    Description.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.create_by
    string    Creator.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.data_type
    string    Field type
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.is_biz_primary
    boolean    Indicates whether it is a service primary key.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.is_partition_key
    boolean    Indicates whether to partition.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.ordinal
    integer    Sequence number.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.not_null
    boolean    Indicates whether the value is empty.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].id
    string    ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].biz_type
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
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].result_description
    string    Result description.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].id
    string    Security level ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].name
    string    Confidentiality name.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_info
    string    Business object information.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.alias
    string    Alias
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].id
    string    ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].dimension_id
    string    Dimension ID, which is a read-only string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].code_table_field_id
    string    Lookup table attribute ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].name_en
    string    Field name.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].name_ch
    string    Service attribute.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].description
    string    Description.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].create_by
    string    Creator.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].data_type
    string    Field type
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].is_biz_primary
    boolean    Indicates whether it is a service primary key.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].is_partition_key
    boolean    Indicates whether to partition.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].not_null
    boolean    Indicates whether the value is empty.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].id
    string    ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].biz_type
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
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].result_description
    string    Result description.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].id
    string    Security level ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].name
    string    Confidentiality name.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_info
    string    Business object information.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].alias
    string    Alias
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].create_by
    string    Creator.
  data.value.records.[N].attributes.[N].dimension.hierarchies.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].attributes.[N].dimension.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].attributes.[N].dimension.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.approval_info.id
    string    Application ID, which is a string
  data.value.records.[N].attributes.[N].dimension.approval_info.tenant_id
    string    Project ID. For details about how to obtain the project ID, see the API path parameter project_id.
  data.value.records.[N].attributes.[N].dimension.approval_info.name_ch
    string    Chinese name of a service.
  data.value.records.[N].attributes.[N].dimension.approval_info.name_en
    string    English name of a service.
  data.value.records.[N].attributes.[N].dimension.approval_info.biz_id
    string    Business ID, which is a string
  data.value.records.[N].attributes.[N].dimension.approval_info.biz_type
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
  data.value.records.[N].attributes.[N].dimension.approval_info.biz_info
    string    Serialized service details. The type is string.
  data.value.records.[N].attributes.[N].dimension.approval_info.biz_info_obj
    object    Service details. The type is object.
  data.value.records.[N].attributes.[N].dimension.approval_info.biz_version
    integer    Service version.
  data.value.records.[N].attributes.[N].dimension.approval_info.biz_status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].attributes.[N].dimension.approval_info.approval_status
    string    Service approval status. This parameter is read-only.
    Options:
    - DEVELOPING: being reviewed
    - APPROVED: approved
    - REJECT: rejected
    - WITHDREW: approval cancellation
  data.value.records.[N].attributes.[N].dimension.approval_info.approval_type
    string    Service review type.
    Options:
    - PUBLISH: released
    - OFFLINE: offline
  data.value.records.[N].attributes.[N].dimension.approval_info.submit_time
    string    Submitted At
  data.value.records.[N].attributes.[N].dimension.approval_info.create_by
    string    Creator.
  data.value.records.[N].attributes.[N].dimension.approval_info.l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.records.[N].attributes.[N].dimension.approval_info.l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].attributes.[N].dimension.approval_info.l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].attributes.[N].dimension.approval_info.approval_time
    string    Review time.
  data.value.records.[N].attributes.[N].dimension.approval_info.approver
    string    Reviewer.
  data.value.records.[N].attributes.[N].dimension.approval_info.email
    string    Email address of the reviewer.
  data.value.records.[N].attributes.[N].dimension.approval_info.msg
    string    Review information.
  data.value.records.[N].attributes.[N].dimension.approval_info.directory_path
    string    Directory tree.
  data.value.records.[N].attributes.[N].dimension.new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].attributes.[N].dimension.new_biz.biz_type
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
  data.value.records.[N].attributes.[N].dimension.new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].attributes.[N].dimension.new_biz.biz_info
    string    Business object information.
  data.value.records.[N].attributes.[N].dimension.new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].attributes.[N].dimension.new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].attributes.[N].dimension.new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.records.[N].attributes.[N].dimension.l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].attributes.[N].dimension.l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].id
    string    ID, which is a string
  data.value.records.[N].attributes.[N].dimension.attributes.[N].dimension_id
    string    Dimension ID, which is a read-only string
  data.value.records.[N].attributes.[N].dimension.attributes.[N].code_table_field_id
    string    Lookup table attribute ID, which is a string
  data.value.records.[N].attributes.[N].dimension.attributes.[N].name_en
    string    Field name.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].name_ch
    string    Service attribute.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].description
    string    Description.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].create_by
    string    Creator.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].data_type
    string    Field type
  data.value.records.[N].attributes.[N].dimension.attributes.[N].domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].attributes.[N].dimension.attributes.[N].data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].is_biz_primary
    boolean    Indicates whether it is a service primary key.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].is_partition_key
    boolean    Indicates whether to partition.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].not_null
    boolean    Indicates whether the value is empty.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.records.[N].attributes.[N].dimension.attributes.[N].stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].quality_infos.[N].id
    string    ID, which is a string
  data.value.records.[N].attributes.[N].dimension.attributes.[N].quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.records.[N].attributes.[N].dimension.attributes.[N].quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.records.[N].attributes.[N].dimension.attributes.[N].quality_infos.[N].biz_type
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
  data.value.records.[N].attributes.[N].dimension.attributes.[N].quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.records.[N].attributes.[N].dimension.attributes.[N].quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].quality_infos.[N].result_description
    string    Result description.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].secrecy_levels.[N].id
    string    Security level ID, which is a string
  data.value.records.[N].attributes.[N].dimension.attributes.[N].secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].secrecy_levels.[N].name
    string    Confidentiality name.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].secrecy_levels.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].attributes.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].attributes.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].attributes.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.biz_info
    string    Business object information.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].attributes.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].attributes.[N].dimension.attributes.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].alias
    string    Alias
  data.value.records.[N].attributes.[N].dimension.attributes.[N].self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].attributes.[N].dimension.attributes.[N].self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].attributes.[N].dimension.mappings.[N].id
    string    ID, which is a string
  data.value.records.[N].attributes.[N].dimension.mappings.[N].name
    string    Name.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].description
    string    Description.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].target_table_id
    string    Destination table ID, which is a string
  data.value.records.[N].attributes.[N].dimension.mappings.[N].src_model_id
    string    ID of the relational model for the source table. The value is a string.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].src_model_name
    string    Source model name.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].view_text
    string    Source of the collected view. The dws view is used reversely.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].target_table_name
    string    Name of the destination table.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].details.[N].id
    string    ID, which is a string
  data.value.records.[N].attributes.[N].dimension.mappings.[N].details.[N].mapping_id
    string    Name.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].details.[N].target_attr_id
    string    ID of the destination attribute, which is a string
  data.value.records.[N].attributes.[N].dimension.mappings.[N].details.[N].target_attr_name
    string    Sort by destination field.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].details.[N].src_table_ids
    string    Source table ID.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].details.[N].src_table_names.[N]
    array<string>    Source table name array, which is read-only.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].details.[N].src_table_db_names.[N]
    array<string>    Database name array of the source table. This parameter is read-only.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].details.[N].src_table_model_ids.[N]
    array<string>    IDs of the relational models for the source tables. The value is a read-only string.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].details.[N].src_table_id_list.[N]
    array<string>    IDs of source tables. The value is a read-only string.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].details.[N].src_attr_ids
    string    ID of a field in the source table.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].details.[N].src_attr_names.[N]
    array<string>    Array of field names in the source table. This parameter is read-only.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].details.[N].src_attr_id_list.[N]
    array<string>    IDs of the source table attributes. The value is a read-only string.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].details.[N].remark
    string    Description.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].details.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].details.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].details.[N].create_by
    string    Creator.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].details.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].details.[N].target_attr
    object    Target attribute.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].source_tables.[N].table1_id
    string    Table 1 ID, which is a string
  data.value.records.[N].attributes.[N].dimension.mappings.[N].source_tables.[N].table2_id
    string    Table 2 ID, which is a string
  data.value.records.[N].attributes.[N].dimension.mappings.[N].source_tables.[N].table1_name
    string    Name of table 1.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].source_tables.[N].table2_name
    string    Name of table 2.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].source_tables.[N].join_type
    string    Association type.
    Options:
    - LEFT: left outer join
    - RIGHT: right outer join
    - INNER: inner join
    - FULL: full connection
  data.value.records.[N].attributes.[N].dimension.mappings.[N].source_tables.[N].join_fields.[N].field1_id
    string    Attribute 1 ID, which is a string
  data.value.records.[N].attributes.[N].dimension.mappings.[N].source_tables.[N].join_fields.[N].field2_id
    string    Attribute 2 ID, which is a string
  data.value.records.[N].attributes.[N].dimension.mappings.[N].source_tables.[N].join_fields.[N].field1_name
    string    Name of attribute 1.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].source_tables.[N].join_fields.[N].field2_name
    string    Name of attribute 2.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].source_fields.[N].target_field_id
    string    ID of the target field, which is a field in the current table. The ID is a string.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].source_fields.[N].target_field_name
    string    Target field code.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].source_fields.[N].field_ids
    string    Source field ID. Use commas (,) to separate multiple IDs.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].source_fields.[N].transform_expression
    string    Conversion expression.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].source_fields.[N].field_names.[N]
    array<string>    List of source field names.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].source_fields.[N].changed
    boolean    Indicates whether a field is changed.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].create_time
    string    Creation time. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].update_time
    string    Update time. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].create_by
    string    Creator.
  data.value.records.[N].attributes.[N].dimension.mappings.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].attributes.[N].dimension.datasource.id
    string    ID, which is a string
  data.value.records.[N].attributes.[N].dimension.datasource.biz_id
    string    Business object information, which is a string
  data.value.records.[N].attributes.[N].dimension.datasource.biz_type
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
  data.value.records.[N].attributes.[N].dimension.datasource.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.records.[N].attributes.[N].dimension.datasource.dw_id
    string    Data connection ID.
  data.value.records.[N].attributes.[N].dimension.datasource.dw_name
    string    Data connection name, which is read-only.
  data.value.records.[N].attributes.[N].dimension.datasource.db_name
    string    Indicates the database name.
  data.value.records.[N].attributes.[N].dimension.datasource.queue_name
    string    Queue required for executing SQL statements through the DLI data connection. This parameter is mandatory when the data connection type is DLI.
  data.value.records.[N].attributes.[N].dimension.datasource.schema
    string    Required by the DWS type.
  data.value.records.[N].attributes.[N].dimension.owner
    string    Asset owner, which is mandatory for creating or updating an asset
  data.value.records.[N].attributes.[N].dimension.obs_location
    string    Foreign Table Path
  data.value.records.[N].attributes.[N].dimension.table_type
    string    Table type
  data.value.records.[N].attributes.[N].dimension.distribute
    string    DISTRIBUTE BY [HASH(column)|REPLICATION].
    Options:
    - HASH: Hashes specified columns and distributes data to specified DNs through mapping.
    - REPLICATION: Each row in the table exists on all DNs, that is, each DN has complete table data.
  data.value.records.[N].attributes.[N].dimension.distribute_column
    string    DISTRIBUTE BY HASH column.
  data.value.records.[N].attributes.[N].dimension.alias
    string    Alias
  data.value.records.[N].attributes.[N].dimension.self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].attributes.[N].dimension.self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].attributes.[N].dimension.self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].attributes.[N].dimension.self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].attributes.[N].dimension.configs
    string    Other Configurations
  data.value.records.[N].attributes.[N].dimension.dev_version
    string    Development environment version, which is a read-only string
  data.value.records.[N].attributes.[N].dimension.prod_version
    string    Production environment version, which is a read-only string
  data.value.records.[N].attributes.[N].dimension.dev_version_name
    string    Version name of the development environment, which is read-only
  data.value.records.[N].attributes.[N].dimension.prod_version_name
    string    Version name of the production environment, which is read-only
  data.value.records.[N].attributes.[N].dimension.env_type
    string    Type of the development and production environment.
    Options:
    - INVALID_TYPE: invalid environment
    - DEV_TYPE: development environment
    - PROD_TYPE: production environment
    - DEV_PROD_TYPE: development and production environment
  data.value.records.[N].attributes.[N].dimension.model_id
    string    Model ID
  data.value.records.[N].attributes.[N].dimension.model.id
    string    ID, which is a string
  data.value.records.[N].attributes.[N].dimension.model.name
    string    Name of the workspace.
  data.value.records.[N].attributes.[N].dimension.model.description
    string    Description.
  data.value.records.[N].attributes.[N].dimension.model.is_physical
    boolean    Indicates whether a table is a physical table.
  data.value.records.[N].attributes.[N].dimension.model.frequent
    boolean    Indicates whether it is commonly used.
  data.value.records.[N].attributes.[N].dimension.model.top
    boolean    Hierarchical governance.
  data.value.records.[N].attributes.[N].dimension.model.level
    string    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  data.value.records.[N].attributes.[N].dimension.model.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.records.[N].attributes.[N].dimension.model.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.model.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].dimension.model.create_by
    string    Creator.
  data.value.records.[N].attributes.[N].dimension.model.update_by
    string    Person who updates the information.
  data.value.records.[N].attributes.[N].dimension.model.type
    string    Defines the workspace type enumeration.
    Options:
    - THIRD_NF: relational modeling
    - DIMENSION: dimensional modeling
  data.value.records.[N].attributes.[N].dimension.model.biz_catalog_ids
    string    {"l1Ids":[],"l2Ids":[],"l3Ids":[]}: ID list of associated service catalogs.
  data.value.records.[N].attributes.[N].dimension.model.databases.[N]
    array<string>    Array of database names.
  data.value.records.[N].attributes.[N].dimension.model.table_model_prefix
    string    Model verification prefix. The value contains a maximum of 100 characters, including digits, letters, and underscores (_), and starts with a letter.
  data.value.records.[N].attributes.[N].is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].attributes.[N].is_partition_key
    boolean    Indicates whether the key is a partition key.
  data.value.records.[N].attributes.[N].is_foreign_key
    boolean    Indicates whether the key is a foreign key. This parameter is read-only.
  data.value.records.[N].attributes.[N].secrecy_levels.[N].id
    string    ID of the security level associated with the attribute. The ID is a string.
  data.value.records.[N].attributes.[N].secrecy_levels.[N].secrecyLevel_id
    string    Security level ID, which is a string
  data.value.records.[N].attributes.[N].secrecy_levels.[N].secrecyLevel_name
    string    Security level name.
  data.value.records.[N].attributes.[N].secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].attributes.[N].secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].attributes.[N].secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].attributes.[N].secrecy_levels.[N].biz_id
    string    Business object ID, which is a string
  data.value.records.[N].attributes.[N].secrecy_levels.[N].biz_type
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
  data.value.records.[N].attributes.[N].secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].attributes.[N].secrecy_levels.[N].update_by
    string    Updater.
  data.value.records.[N].attributes.[N].secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].description
    string    Description.
  data.value.records.[N].attributes.[N].data_type
    string    Field type
  data.value.records.[N].attributes.[N].domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].attributes.[N].data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].attributes.[N].name_en
    string    English name of the user.
  data.value.records.[N].attributes.[N].name_ch
    string    Chinese name.
  data.value.records.[N].attributes.[N].not_null
    boolean    Indicates whether the value is empty.
  data.value.records.[N].attributes.[N].attribute_type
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
  data.value.records.[N].attributes.[N].stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.records.[N].attributes.[N].stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.records.[N].attributes.[N].quality_infos.[N].id
    string    ID, which is a string
  data.value.records.[N].attributes.[N].quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.records.[N].attributes.[N].quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.records.[N].attributes.[N].quality_infos.[N].biz_type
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
  data.value.records.[N].attributes.[N].quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.records.[N].attributes.[N].quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.records.[N].attributes.[N].quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.records.[N].attributes.[N].quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.records.[N].attributes.[N].quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.records.[N].attributes.[N].quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.records.[N].attributes.[N].quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.records.[N].attributes.[N].quality_infos.[N].result_description
    string    Result description.
  data.value.records.[N].attributes.[N].quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].attributes.[N].quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].attributes.[N].quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].attributes.[N].alias
    string    Alias
  data.value.records.[N].attributes.[N].self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].attributes.[N].self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].attributes.[N].self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].attributes.[N].self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].mappings.[N].id
    string    ID, which is a string
  data.value.records.[N].mappings.[N].name
    string    Name.
  data.value.records.[N].mappings.[N].description
    string    Description.
  data.value.records.[N].mappings.[N].target_table_id
    string    Destination table ID, which is a string
  data.value.records.[N].mappings.[N].src_model_id
    string    ID of the relational model for the source table. The value is a string.
  data.value.records.[N].mappings.[N].src_model_name
    string    Source model name.
  data.value.records.[N].mappings.[N].view_text
    string    Source of the collected view. The dws view is used reversely.
  data.value.records.[N].mappings.[N].target_table_name
    string    Name of the destination table.
  data.value.records.[N].mappings.[N].details.[N].id
    string    ID, which is a string
  data.value.records.[N].mappings.[N].details.[N].mapping_id
    string    Name.
  data.value.records.[N].mappings.[N].details.[N].target_attr_id
    string    ID of the destination attribute, which is a string
  data.value.records.[N].mappings.[N].details.[N].target_attr_name
    string    Sort by destination field.
  data.value.records.[N].mappings.[N].details.[N].src_table_ids
    string    Source table ID.
  data.value.records.[N].mappings.[N].details.[N].src_table_names.[N]
    array<string>    Source table name array, which is read-only.
  data.value.records.[N].mappings.[N].details.[N].src_table_db_names.[N]
    array<string>    Database name array of the source table. This parameter is read-only.
  data.value.records.[N].mappings.[N].details.[N].src_table_model_ids.[N]
    array<string>    IDs of the relational models for the source tables. The value is a read-only string.
  data.value.records.[N].mappings.[N].details.[N].src_table_id_list.[N]
    array<string>    IDs of source tables. The value is a read-only string.
  data.value.records.[N].mappings.[N].details.[N].src_attr_ids
    string    ID of a field in the source table.
  data.value.records.[N].mappings.[N].details.[N].src_attr_names.[N]
    array<string>    Array of field names in the source table. This parameter is read-only.
  data.value.records.[N].mappings.[N].details.[N].src_attr_id_list.[N]
    array<string>    IDs of the source table attributes. The value is a read-only string.
  data.value.records.[N].mappings.[N].details.[N].remark
    string    Description.
  data.value.records.[N].mappings.[N].details.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].mappings.[N].details.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].mappings.[N].details.[N].create_by
    string    Creator.
  data.value.records.[N].mappings.[N].details.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].mappings.[N].details.[N].target_attr
    object    Target attribute.
  data.value.records.[N].mappings.[N].source_tables.[N].table1_id
    string    Table 1 ID, which is a string
  data.value.records.[N].mappings.[N].source_tables.[N].table2_id
    string    Table 2 ID, which is a string
  data.value.records.[N].mappings.[N].source_tables.[N].table1_name
    string    Name of table 1.
  data.value.records.[N].mappings.[N].source_tables.[N].table2_name
    string    Name of table 2.
  data.value.records.[N].mappings.[N].source_tables.[N].join_type
    string    Association type.
    Options:
    - LEFT: left outer join
    - RIGHT: right outer join
    - INNER: inner join
    - FULL: full connection
  data.value.records.[N].mappings.[N].source_tables.[N].join_fields.[N].field1_id
    string    Attribute 1 ID, which is a string
  data.value.records.[N].mappings.[N].source_tables.[N].join_fields.[N].field2_id
    string    Attribute 2 ID, which is a string
  data.value.records.[N].mappings.[N].source_tables.[N].join_fields.[N].field1_name
    string    Name of attribute 1.
  data.value.records.[N].mappings.[N].source_tables.[N].join_fields.[N].field2_name
    string    Name of attribute 2.
  data.value.records.[N].mappings.[N].source_fields.[N].target_field_id
    string    ID of the target field, which is a field in the current table. The ID is a string.
  data.value.records.[N].mappings.[N].source_fields.[N].target_field_name
    string    Target field code.
  data.value.records.[N].mappings.[N].source_fields.[N].field_ids
    string    Source field ID. Use commas (,) to separate multiple IDs.
  data.value.records.[N].mappings.[N].source_fields.[N].transform_expression
    string    Conversion expression.
  data.value.records.[N].mappings.[N].source_fields.[N].field_names.[N]
    array<string>    List of source field names.
  data.value.records.[N].mappings.[N].source_fields.[N].changed
    boolean    Indicates whether a field is changed.
  data.value.records.[N].mappings.[N].create_time
    string    Creation time. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].mappings.[N].update_time
    string    Update time. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].mappings.[N].create_by
    string    Creator.
  data.value.records.[N].mappings.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].measures.[N].id
    string    ID, which is a string
  data.value.records.[N].measures.[N].fact_logic_table_id
    string    Fact table ID, which is a read-only string
  data.value.records.[N].measures.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].measures.[N].dimension_id
    string    Dimension ID, which is a string
  data.value.records.[N].measures.[N].dimension_attr_id
    string    Dimension attribute ID, which is a string
  data.value.records.[N].measures.[N].role
    string    Dimension role.
  data.value.records.[N].measures.[N].dimension.id
    string    ID string (It is read-only for creation and mandatory for update.)
  data.value.records.[N].measures.[N].dimension.name_en
    string    Dimension name in English
  data.value.records.[N].measures.[N].dimension.dimension_type
    string    Dimension type (The dimension type can be changed from a common dimension to a hierarchical dimension during an update, and cannot be changed in other scenarios.)
    Enumerated values:
      - **COMMON**: common dimension
      - **LOOKUP**: lookup table dimension
      - **HIERARCHIES**: hierarchical dimension
  data.value.records.[N].measures.[N].dimension.name_ch
    string    Dimension name
  data.value.records.[N].measures.[N].dimension.description
    string    Description.
  data.value.records.[N].measures.[N].dimension.create_by
    string    Creator.
  data.value.records.[N].measures.[N].dimension.update_by
    string    Person who updates the information.
  data.value.records.[N].measures.[N].dimension.code_table_id
    string    Referenced lookup table ID (mandatory for creating or updating a lookup table dimension). The value is a string.
  data.value.records.[N].measures.[N].dimension.code_table.id
    string    Lookup table ID, which is a string
  data.value.records.[N].measures.[N].dimension.code_table.name_en
    string    Table name, in English.
  data.value.records.[N].measures.[N].dimension.code_table.name_ch
    string    Table name, in Chinese.
  data.value.records.[N].measures.[N].dimension.code_table.tb_version
    integer    Table version.
  data.value.records.[N].measures.[N].dimension.code_table.directory_id
    string    Directory ID, which is a string
  data.value.records.[N].measures.[N].dimension.code_table.directory_path
    string    Directory tree.
  data.value.records.[N].measures.[N].dimension.code_table.description
    string    Description.
  data.value.records.[N].measures.[N].dimension.code_table.create_by
    string    Creator.
  data.value.records.[N].measures.[N].dimension.code_table.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].measures.[N].dimension.code_table.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.code_table.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.id
    string    Application ID, which is a string
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.tenant_id
    string    Project ID. For details about how to obtain the project ID, see the API path parameter project_id.
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.name_ch
    string    Chinese name of a service.
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.name_en
    string    English name of a service.
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.biz_id
    string    Business ID, which is a string
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.biz_type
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
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.biz_info
    string    Serialized service details. The type is string.
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.biz_info_obj
    object    Service details. The type is object.
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.biz_version
    integer    Service version.
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.biz_status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.approval_status
    string    Service approval status. This parameter is read-only.
    Options:
    - DEVELOPING: being reviewed
    - APPROVED: approved
    - REJECT: rejected
    - WITHDREW: approval cancellation
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.approval_type
    string    Service review type.
    Options:
    - PUBLISH: released
    - OFFLINE: offline
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.submit_time
    string    Submitted At
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.create_by
    string    Creator.
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.approval_time
    string    Review time.
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.approver
    string    Reviewer.
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.email
    string    Email address of the reviewer.
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.msg
    string    Review information.
  data.value.records.[N].measures.[N].dimension.code_table.approval_info.directory_path
    string    Directory tree.
  data.value.records.[N].measures.[N].dimension.code_table.new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].measures.[N].dimension.code_table.new_biz.biz_type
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
  data.value.records.[N].measures.[N].dimension.code_table.new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].measures.[N].dimension.code_table.new_biz.biz_info
    string    Business object information.
  data.value.records.[N].measures.[N].dimension.code_table.new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].measures.[N].dimension.code_table.new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].measures.[N].dimension.code_table.new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.code_table.new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.code_table.code_table_fields.[N].id
    string    Lookup table field ID, which is a string
  data.value.records.[N].measures.[N].dimension.code_table.code_table_fields.[N].code_table_id
    string    ID of the lookup table (mandatory for update), which is a string
  data.value.records.[N].measures.[N].dimension.code_table.code_table_fields.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].measures.[N].dimension.code_table.code_table_fields.[N].name_en
    string    Field name, in English.
  data.value.records.[N].measures.[N].dimension.code_table.code_table_fields.[N].name_ch
    string    Field name, in Chinese.
  data.value.records.[N].measures.[N].dimension.code_table.code_table_fields.[N].description
    string    Description.
  data.value.records.[N].measures.[N].dimension.code_table.code_table_fields.[N].data_type
    string    Field type
  data.value.records.[N].measures.[N].dimension.code_table.code_table_fields.[N].domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].measures.[N].dimension.code_table.code_table_fields.[N].data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].measures.[N].dimension.code_table.code_table_fields.[N].is_unique_key
    boolean    Whether the field is unique.
  data.value.records.[N].measures.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].id
    string    Lookup table field ID, which is a string
  data.value.records.[N].measures.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].fd_id
    string    Attribute ID of the lookup table, which is a string
  data.value.records.[N].measures.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].fd_value
    string    Code list attribute value.
  data.value.records.[N].measures.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].measures.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].description
    string    Description.
  data.value.records.[N].measures.[N].dimension.code_table.code_table_fields.[N].count_field_values
    integer    Total number of lookup table attribute values.
  data.value.records.[N].measures.[N].dimension.l1_id
    string    Subject area group ID, which is a read-only string
  data.value.records.[N].measures.[N].dimension.l2_id
    string    Subject area ID. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].measures.[N].dimension.l3_id
    string    Business object ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].id
    string    ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].name
    string    Level name.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].id
    string    ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].hierarchies_id
    string    Level ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr_id
    string    Attribute ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].level
    integer    Indicates the layer.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr_name_en
    string    Referenced attribute code.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr_name_ch
    string    Referenced attribute name, which is read-only.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attr_ids.[N]
    array<string>    Details attribute ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attr_name_ens.[N]
    array<string>    Details attribute in English.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attr_name_chs.[N]
    array<string>    Details attribute in Chinese, which is read-only.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.id
    string    ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.dimension_id
    string    Dimension ID, which is a read-only string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.code_table_field_id
    string    Lookup table attribute ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.name_en
    string    Field name.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.name_ch
    string    Service attribute.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.description
    string    Description.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.create_by
    string    Creator.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.data_type
    string    Field type
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.is_biz_primary
    boolean    Indicates whether it is a service primary key.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.is_partition_key
    boolean    Indicates whether to partition.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.ordinal
    integer    Sequence number.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.not_null
    boolean    Indicates whether the value is empty.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].id
    string    ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].biz_type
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
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].result_description
    string    Result description.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].id
    string    Security level ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].name
    string    Confidentiality name.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_info
    string    Business object information.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.alias
    string    Alias
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].id
    string    ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].dimension_id
    string    Dimension ID, which is a read-only string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].code_table_field_id
    string    Lookup table attribute ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].name_en
    string    Field name.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].name_ch
    string    Service attribute.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].description
    string    Description.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].create_by
    string    Creator.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].data_type
    string    Field type
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].is_biz_primary
    boolean    Indicates whether it is a service primary key.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].is_partition_key
    boolean    Indicates whether to partition.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].not_null
    boolean    Indicates whether the value is empty.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].id
    string    ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].biz_type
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
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].result_description
    string    Result description.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].id
    string    Security level ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].name
    string    Confidentiality name.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_info
    string    Business object information.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].alias
    string    Alias
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].create_by
    string    Creator.
  data.value.records.[N].measures.[N].dimension.hierarchies.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].measures.[N].dimension.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].measures.[N].dimension.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.approval_info.id
    string    Application ID, which is a string
  data.value.records.[N].measures.[N].dimension.approval_info.tenant_id
    string    Project ID. For details about how to obtain the project ID, see the API path parameter project_id.
  data.value.records.[N].measures.[N].dimension.approval_info.name_ch
    string    Chinese name of a service.
  data.value.records.[N].measures.[N].dimension.approval_info.name_en
    string    English name of a service.
  data.value.records.[N].measures.[N].dimension.approval_info.biz_id
    string    Business ID, which is a string
  data.value.records.[N].measures.[N].dimension.approval_info.biz_type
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
  data.value.records.[N].measures.[N].dimension.approval_info.biz_info
    string    Serialized service details. The type is string.
  data.value.records.[N].measures.[N].dimension.approval_info.biz_info_obj
    object    Service details. The type is object.
  data.value.records.[N].measures.[N].dimension.approval_info.biz_version
    integer    Service version.
  data.value.records.[N].measures.[N].dimension.approval_info.biz_status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].measures.[N].dimension.approval_info.approval_status
    string    Service approval status. This parameter is read-only.
    Options:
    - DEVELOPING: being reviewed
    - APPROVED: approved
    - REJECT: rejected
    - WITHDREW: approval cancellation
  data.value.records.[N].measures.[N].dimension.approval_info.approval_type
    string    Service review type.
    Options:
    - PUBLISH: released
    - OFFLINE: offline
  data.value.records.[N].measures.[N].dimension.approval_info.submit_time
    string    Submitted At
  data.value.records.[N].measures.[N].dimension.approval_info.create_by
    string    Creator.
  data.value.records.[N].measures.[N].dimension.approval_info.l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.records.[N].measures.[N].dimension.approval_info.l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].measures.[N].dimension.approval_info.l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].measures.[N].dimension.approval_info.approval_time
    string    Review time.
  data.value.records.[N].measures.[N].dimension.approval_info.approver
    string    Reviewer.
  data.value.records.[N].measures.[N].dimension.approval_info.email
    string    Email address of the reviewer.
  data.value.records.[N].measures.[N].dimension.approval_info.msg
    string    Review information.
  data.value.records.[N].measures.[N].dimension.approval_info.directory_path
    string    Directory tree.
  data.value.records.[N].measures.[N].dimension.new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].measures.[N].dimension.new_biz.biz_type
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
  data.value.records.[N].measures.[N].dimension.new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].measures.[N].dimension.new_biz.biz_info
    string    Business object information.
  data.value.records.[N].measures.[N].dimension.new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].measures.[N].dimension.new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].measures.[N].dimension.new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.records.[N].measures.[N].dimension.l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].measures.[N].dimension.l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].measures.[N].dimension.attributes.[N].id
    string    ID, which is a string
  data.value.records.[N].measures.[N].dimension.attributes.[N].dimension_id
    string    Dimension ID, which is a read-only string
  data.value.records.[N].measures.[N].dimension.attributes.[N].code_table_field_id
    string    Lookup table attribute ID, which is a string
  data.value.records.[N].measures.[N].dimension.attributes.[N].name_en
    string    Field name.
  data.value.records.[N].measures.[N].dimension.attributes.[N].name_ch
    string    Service attribute.
  data.value.records.[N].measures.[N].dimension.attributes.[N].description
    string    Description.
  data.value.records.[N].measures.[N].dimension.attributes.[N].create_by
    string    Creator.
  data.value.records.[N].measures.[N].dimension.attributes.[N].data_type
    string    Field type
  data.value.records.[N].measures.[N].dimension.attributes.[N].domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].measures.[N].dimension.attributes.[N].data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].measures.[N].dimension.attributes.[N].is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].measures.[N].dimension.attributes.[N].is_biz_primary
    boolean    Indicates whether it is a service primary key.
  data.value.records.[N].measures.[N].dimension.attributes.[N].is_partition_key
    boolean    Indicates whether to partition.
  data.value.records.[N].measures.[N].dimension.attributes.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].measures.[N].dimension.attributes.[N].not_null
    boolean    Indicates whether the value is empty.
  data.value.records.[N].measures.[N].dimension.attributes.[N].stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.records.[N].measures.[N].dimension.attributes.[N].stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.records.[N].measures.[N].dimension.attributes.[N].quality_infos.[N].id
    string    ID, which is a string
  data.value.records.[N].measures.[N].dimension.attributes.[N].quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.records.[N].measures.[N].dimension.attributes.[N].quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.records.[N].measures.[N].dimension.attributes.[N].quality_infos.[N].biz_type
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
  data.value.records.[N].measures.[N].dimension.attributes.[N].quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.records.[N].measures.[N].dimension.attributes.[N].quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.records.[N].measures.[N].dimension.attributes.[N].quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.records.[N].measures.[N].dimension.attributes.[N].quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.records.[N].measures.[N].dimension.attributes.[N].quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.records.[N].measures.[N].dimension.attributes.[N].quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.records.[N].measures.[N].dimension.attributes.[N].quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.records.[N].measures.[N].dimension.attributes.[N].quality_infos.[N].result_description
    string    Result description.
  data.value.records.[N].measures.[N].dimension.attributes.[N].quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].measures.[N].dimension.attributes.[N].quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].measures.[N].dimension.attributes.[N].quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.attributes.[N].quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.attributes.[N].secrecy_levels.[N].id
    string    Security level ID, which is a string
  data.value.records.[N].measures.[N].dimension.attributes.[N].secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].measures.[N].dimension.attributes.[N].secrecy_levels.[N].name
    string    Confidentiality name.
  data.value.records.[N].measures.[N].dimension.attributes.[N].secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].measures.[N].dimension.attributes.[N].secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].measures.[N].dimension.attributes.[N].secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].measures.[N].dimension.attributes.[N].secrecy_levels.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].measures.[N].dimension.attributes.[N].secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.attributes.[N].secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].measures.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].measures.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].measures.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.biz_info
    string    Business object information.
  data.value.records.[N].measures.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].measures.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].measures.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.attributes.[N].status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].measures.[N].dimension.attributes.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.attributes.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.attributes.[N].alias
    string    Alias
  data.value.records.[N].measures.[N].dimension.attributes.[N].self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].measures.[N].dimension.attributes.[N].self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].measures.[N].dimension.attributes.[N].self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].measures.[N].dimension.attributes.[N].self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].measures.[N].dimension.mappings.[N].id
    string    ID, which is a string
  data.value.records.[N].measures.[N].dimension.mappings.[N].name
    string    Name.
  data.value.records.[N].measures.[N].dimension.mappings.[N].description
    string    Description.
  data.value.records.[N].measures.[N].dimension.mappings.[N].target_table_id
    string    Destination table ID, which is a string
  data.value.records.[N].measures.[N].dimension.mappings.[N].src_model_id
    string    ID of the relational model for the source table. The value is a string.
  data.value.records.[N].measures.[N].dimension.mappings.[N].src_model_name
    string    Source model name.
  data.value.records.[N].measures.[N].dimension.mappings.[N].view_text
    string    Source of the collected view. The dws view is used reversely.
  data.value.records.[N].measures.[N].dimension.mappings.[N].target_table_name
    string    Name of the destination table.
  data.value.records.[N].measures.[N].dimension.mappings.[N].details.[N].id
    string    ID, which is a string
  data.value.records.[N].measures.[N].dimension.mappings.[N].details.[N].mapping_id
    string    Name.
  data.value.records.[N].measures.[N].dimension.mappings.[N].details.[N].target_attr_id
    string    ID of the destination attribute, which is a string
  data.value.records.[N].measures.[N].dimension.mappings.[N].details.[N].target_attr_name
    string    Sort by destination field.
  data.value.records.[N].measures.[N].dimension.mappings.[N].details.[N].src_table_ids
    string    Source table ID.
  data.value.records.[N].measures.[N].dimension.mappings.[N].details.[N].src_table_names.[N]
    array<string>    Source table name array, which is read-only.
  data.value.records.[N].measures.[N].dimension.mappings.[N].details.[N].src_table_db_names.[N]
    array<string>    Database name array of the source table. This parameter is read-only.
  data.value.records.[N].measures.[N].dimension.mappings.[N].details.[N].src_table_model_ids.[N]
    array<string>    IDs of the relational models for the source tables. The value is a read-only string.
  data.value.records.[N].measures.[N].dimension.mappings.[N].details.[N].src_table_id_list.[N]
    array<string>    IDs of source tables. The value is a read-only string.
  data.value.records.[N].measures.[N].dimension.mappings.[N].details.[N].src_attr_ids
    string    ID of a field in the source table.
  data.value.records.[N].measures.[N].dimension.mappings.[N].details.[N].src_attr_names.[N]
    array<string>    Array of field names in the source table. This parameter is read-only.
  data.value.records.[N].measures.[N].dimension.mappings.[N].details.[N].src_attr_id_list.[N]
    array<string>    IDs of the source table attributes. The value is a read-only string.
  data.value.records.[N].measures.[N].dimension.mappings.[N].details.[N].remark
    string    Description.
  data.value.records.[N].measures.[N].dimension.mappings.[N].details.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.mappings.[N].details.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.mappings.[N].details.[N].create_by
    string    Creator.
  data.value.records.[N].measures.[N].dimension.mappings.[N].details.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].measures.[N].dimension.mappings.[N].details.[N].target_attr
    object    Target attribute.
  data.value.records.[N].measures.[N].dimension.mappings.[N].source_tables.[N].table1_id
    string    Table 1 ID, which is a string
  data.value.records.[N].measures.[N].dimension.mappings.[N].source_tables.[N].table2_id
    string    Table 2 ID, which is a string
  data.value.records.[N].measures.[N].dimension.mappings.[N].source_tables.[N].table1_name
    string    Name of table 1.
  data.value.records.[N].measures.[N].dimension.mappings.[N].source_tables.[N].table2_name
    string    Name of table 2.
  data.value.records.[N].measures.[N].dimension.mappings.[N].source_tables.[N].join_type
    string    Association type.
    Options:
    - LEFT: left outer join
    - RIGHT: right outer join
    - INNER: inner join
    - FULL: full connection
  data.value.records.[N].measures.[N].dimension.mappings.[N].source_tables.[N].join_fields.[N].field1_id
    string    Attribute 1 ID, which is a string
  data.value.records.[N].measures.[N].dimension.mappings.[N].source_tables.[N].join_fields.[N].field2_id
    string    Attribute 2 ID, which is a string
  data.value.records.[N].measures.[N].dimension.mappings.[N].source_tables.[N].join_fields.[N].field1_name
    string    Name of attribute 1.
  data.value.records.[N].measures.[N].dimension.mappings.[N].source_tables.[N].join_fields.[N].field2_name
    string    Name of attribute 2.
  data.value.records.[N].measures.[N].dimension.mappings.[N].source_fields.[N].target_field_id
    string    ID of the target field, which is a field in the current table. The ID is a string.
  data.value.records.[N].measures.[N].dimension.mappings.[N].source_fields.[N].target_field_name
    string    Target field code.
  data.value.records.[N].measures.[N].dimension.mappings.[N].source_fields.[N].field_ids
    string    Source field ID. Use commas (,) to separate multiple IDs.
  data.value.records.[N].measures.[N].dimension.mappings.[N].source_fields.[N].transform_expression
    string    Conversion expression.
  data.value.records.[N].measures.[N].dimension.mappings.[N].source_fields.[N].field_names.[N]
    array<string>    List of source field names.
  data.value.records.[N].measures.[N].dimension.mappings.[N].source_fields.[N].changed
    boolean    Indicates whether a field is changed.
  data.value.records.[N].measures.[N].dimension.mappings.[N].create_time
    string    Creation time. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.mappings.[N].update_time
    string    Update time. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.mappings.[N].create_by
    string    Creator.
  data.value.records.[N].measures.[N].dimension.mappings.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].measures.[N].dimension.datasource.id
    string    ID, which is a string
  data.value.records.[N].measures.[N].dimension.datasource.biz_id
    string    Business object information, which is a string
  data.value.records.[N].measures.[N].dimension.datasource.biz_type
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
  data.value.records.[N].measures.[N].dimension.datasource.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.records.[N].measures.[N].dimension.datasource.dw_id
    string    Data connection ID.
  data.value.records.[N].measures.[N].dimension.datasource.dw_name
    string    Data connection name, which is read-only.
  data.value.records.[N].measures.[N].dimension.datasource.db_name
    string    Indicates the database name.
  data.value.records.[N].measures.[N].dimension.datasource.queue_name
    string    Queue required for executing SQL statements through the DLI data connection. This parameter is mandatory when the data connection type is DLI.
  data.value.records.[N].measures.[N].dimension.datasource.schema
    string    Required by the DWS type.
  data.value.records.[N].measures.[N].dimension.owner
    string    Asset owner, which is mandatory for creating or updating an asset
  data.value.records.[N].measures.[N].dimension.obs_location
    string    Foreign Table Path
  data.value.records.[N].measures.[N].dimension.table_type
    string    Table type
  data.value.records.[N].measures.[N].dimension.distribute
    string    DISTRIBUTE BY [HASH(column)|REPLICATION].
    Options:
    - HASH: Hashes specified columns and distributes data to specified DNs through mapping.
    - REPLICATION: Each row in the table exists on all DNs, that is, each DN has complete table data.
  data.value.records.[N].measures.[N].dimension.distribute_column
    string    DISTRIBUTE BY HASH column.
  data.value.records.[N].measures.[N].dimension.alias
    string    Alias
  data.value.records.[N].measures.[N].dimension.self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].measures.[N].dimension.self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].measures.[N].dimension.self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].measures.[N].dimension.self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].measures.[N].dimension.configs
    string    Other Configurations
  data.value.records.[N].measures.[N].dimension.dev_version
    string    Development environment version, which is a read-only string
  data.value.records.[N].measures.[N].dimension.prod_version
    string    Production environment version, which is a read-only string
  data.value.records.[N].measures.[N].dimension.dev_version_name
    string    Version name of the development environment, which is read-only
  data.value.records.[N].measures.[N].dimension.prod_version_name
    string    Version name of the production environment, which is read-only
  data.value.records.[N].measures.[N].dimension.env_type
    string    Type of the development and production environment.
    Options:
    - INVALID_TYPE: invalid environment
    - DEV_TYPE: development environment
    - PROD_TYPE: production environment
    - DEV_PROD_TYPE: development and production environment
  data.value.records.[N].measures.[N].dimension.model_id
    string    Model ID
  data.value.records.[N].measures.[N].dimension.model.id
    string    ID, which is a string
  data.value.records.[N].measures.[N].dimension.model.name
    string    Name of the workspace.
  data.value.records.[N].measures.[N].dimension.model.description
    string    Description.
  data.value.records.[N].measures.[N].dimension.model.is_physical
    boolean    Indicates whether a table is a physical table.
  data.value.records.[N].measures.[N].dimension.model.frequent
    boolean    Indicates whether it is commonly used.
  data.value.records.[N].measures.[N].dimension.model.top
    boolean    Hierarchical governance.
  data.value.records.[N].measures.[N].dimension.model.level
    string    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  data.value.records.[N].measures.[N].dimension.model.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.records.[N].measures.[N].dimension.model.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.model.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].dimension.model.create_by
    string    Creator.
  data.value.records.[N].measures.[N].dimension.model.update_by
    string    Person who updates the information.
  data.value.records.[N].measures.[N].dimension.model.type
    string    Defines the workspace type enumeration.
    Options:
    - THIRD_NF: relational modeling
    - DIMENSION: dimensional modeling
  data.value.records.[N].measures.[N].dimension.model.biz_catalog_ids
    string    {"l1Ids":[],"l2Ids":[],"l3Ids":[]}: ID list of associated service catalogs.
  data.value.records.[N].measures.[N].dimension.model.databases.[N]
    array<string>    Array of database names.
  data.value.records.[N].measures.[N].dimension.model.table_model_prefix
    string    Model verification prefix. The value contains a maximum of 100 characters, including digits, letters, and underscores (_), and starts with a letter.
  data.value.records.[N].measures.[N].is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].measures.[N].is_partition_key
    boolean    Indicates whether the key is a partition key.
  data.value.records.[N].measures.[N].is_foreign_key
    boolean    Indicates whether the key is a foreign key. This parameter is read-only.
  data.value.records.[N].measures.[N].secrecy_levels.[N].id
    string    ID of the security level associated with the attribute. The ID is a string.
  data.value.records.[N].measures.[N].secrecy_levels.[N].secrecyLevel_id
    string    Security level ID, which is a string
  data.value.records.[N].measures.[N].secrecy_levels.[N].secrecyLevel_name
    string    Security level name.
  data.value.records.[N].measures.[N].secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].measures.[N].secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].measures.[N].secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].measures.[N].secrecy_levels.[N].biz_id
    string    Business object ID, which is a string
  data.value.records.[N].measures.[N].secrecy_levels.[N].biz_type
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
  data.value.records.[N].measures.[N].secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].measures.[N].secrecy_levels.[N].update_by
    string    Updater.
  data.value.records.[N].measures.[N].secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].description
    string    Description.
  data.value.records.[N].measures.[N].data_type
    string    Field type
  data.value.records.[N].measures.[N].domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].measures.[N].data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].measures.[N].name_en
    string    English name of the user.
  data.value.records.[N].measures.[N].name_ch
    string    Chinese name.
  data.value.records.[N].measures.[N].not_null
    boolean    Indicates whether the value is empty.
  data.value.records.[N].measures.[N].attribute_type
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
  data.value.records.[N].measures.[N].stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.records.[N].measures.[N].stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.records.[N].measures.[N].quality_infos.[N].id
    string    ID, which is a string
  data.value.records.[N].measures.[N].quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.records.[N].measures.[N].quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.records.[N].measures.[N].quality_infos.[N].biz_type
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
  data.value.records.[N].measures.[N].quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.records.[N].measures.[N].quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.records.[N].measures.[N].quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.records.[N].measures.[N].quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.records.[N].measures.[N].quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.records.[N].measures.[N].quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.records.[N].measures.[N].quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.records.[N].measures.[N].quality_infos.[N].result_description
    string    Result description.
  data.value.records.[N].measures.[N].quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].measures.[N].quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].measures.[N].quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].measures.[N].alias
    string    Alias
  data.value.records.[N].measures.[N].self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].measures.[N].self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].measures.[N].self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].measures.[N].self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].table_attributes.[N].id
    string    ID, which is a string
  data.value.records.[N].table_attributes.[N].fact_logic_table_id
    string    Fact table ID, which is a read-only string
  data.value.records.[N].table_attributes.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].table_attributes.[N].dimension_id
    string    Dimension ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension_attr_id
    string    Dimension attribute ID, which is a string
  data.value.records.[N].table_attributes.[N].role
    string    Dimension role.
  data.value.records.[N].table_attributes.[N].dimension.id
    string    ID string (It is read-only for creation and mandatory for update.)
  data.value.records.[N].table_attributes.[N].dimension.name_en
    string    Dimension name in English
  data.value.records.[N].table_attributes.[N].dimension.dimension_type
    string    Dimension type (The dimension type can be changed from a common dimension to a hierarchical dimension during an update, and cannot be changed in other scenarios.)
    Enumerated values:
      - **COMMON**: common dimension
      - **LOOKUP**: lookup table dimension
      - **HIERARCHIES**: hierarchical dimension
  data.value.records.[N].table_attributes.[N].dimension.name_ch
    string    Dimension name
  data.value.records.[N].table_attributes.[N].dimension.description
    string    Description.
  data.value.records.[N].table_attributes.[N].dimension.create_by
    string    Creator.
  data.value.records.[N].table_attributes.[N].dimension.update_by
    string    Person who updates the information.
  data.value.records.[N].table_attributes.[N].dimension.code_table_id
    string    Referenced lookup table ID (mandatory for creating or updating a lookup table dimension). The value is a string.
  data.value.records.[N].table_attributes.[N].dimension.code_table.id
    string    Lookup table ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.code_table.name_en
    string    Table name, in English.
  data.value.records.[N].table_attributes.[N].dimension.code_table.name_ch
    string    Table name, in Chinese.
  data.value.records.[N].table_attributes.[N].dimension.code_table.tb_version
    integer    Table version.
  data.value.records.[N].table_attributes.[N].dimension.code_table.directory_id
    string    Directory ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.code_table.directory_path
    string    Directory tree.
  data.value.records.[N].table_attributes.[N].dimension.code_table.description
    string    Description.
  data.value.records.[N].table_attributes.[N].dimension.code_table.create_by
    string    Creator.
  data.value.records.[N].table_attributes.[N].dimension.code_table.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].table_attributes.[N].dimension.code_table.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.code_table.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.id
    string    Application ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.tenant_id
    string    Project ID. For details about how to obtain the project ID, see the API path parameter project_id.
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.name_ch
    string    Chinese name of a service.
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.name_en
    string    English name of a service.
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.biz_id
    string    Business ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.biz_type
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
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.biz_info
    string    Serialized service details. The type is string.
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.biz_info_obj
    object    Service details. The type is object.
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.biz_version
    integer    Service version.
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.biz_status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.approval_status
    string    Service approval status. This parameter is read-only.
    Options:
    - DEVELOPING: being reviewed
    - APPROVED: approved
    - REJECT: rejected
    - WITHDREW: approval cancellation
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.approval_type
    string    Service review type.
    Options:
    - PUBLISH: released
    - OFFLINE: offline
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.submit_time
    string    Submitted At
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.create_by
    string    Creator.
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.approval_time
    string    Review time.
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.approver
    string    Reviewer.
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.email
    string    Email address of the reviewer.
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.msg
    string    Review information.
  data.value.records.[N].table_attributes.[N].dimension.code_table.approval_info.directory_path
    string    Directory tree.
  data.value.records.[N].table_attributes.[N].dimension.code_table.new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.code_table.new_biz.biz_type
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
  data.value.records.[N].table_attributes.[N].dimension.code_table.new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.code_table.new_biz.biz_info
    string    Business object information.
  data.value.records.[N].table_attributes.[N].dimension.code_table.new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].table_attributes.[N].dimension.code_table.new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].table_attributes.[N].dimension.code_table.new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.code_table.new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.code_table.code_table_fields.[N].id
    string    Lookup table field ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.code_table.code_table_fields.[N].code_table_id
    string    ID of the lookup table (mandatory for update), which is a string
  data.value.records.[N].table_attributes.[N].dimension.code_table.code_table_fields.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].table_attributes.[N].dimension.code_table.code_table_fields.[N].name_en
    string    Field name, in English.
  data.value.records.[N].table_attributes.[N].dimension.code_table.code_table_fields.[N].name_ch
    string    Field name, in Chinese.
  data.value.records.[N].table_attributes.[N].dimension.code_table.code_table_fields.[N].description
    string    Description.
  data.value.records.[N].table_attributes.[N].dimension.code_table.code_table_fields.[N].data_type
    string    Field type
  data.value.records.[N].table_attributes.[N].dimension.code_table.code_table_fields.[N].domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].table_attributes.[N].dimension.code_table.code_table_fields.[N].data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].table_attributes.[N].dimension.code_table.code_table_fields.[N].is_unique_key
    boolean    Whether the field is unique.
  data.value.records.[N].table_attributes.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].id
    string    Lookup table field ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].fd_id
    string    Attribute ID of the lookup table, which is a string
  data.value.records.[N].table_attributes.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].fd_value
    string    Code list attribute value.
  data.value.records.[N].table_attributes.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].table_attributes.[N].dimension.code_table.code_table_fields.[N].code_table_field_values.[N].description
    string    Description.
  data.value.records.[N].table_attributes.[N].dimension.code_table.code_table_fields.[N].count_field_values
    integer    Total number of lookup table attribute values.
  data.value.records.[N].table_attributes.[N].dimension.l1_id
    string    Subject area group ID, which is a read-only string
  data.value.records.[N].table_attributes.[N].dimension.l2_id
    string    Subject area ID. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].table_attributes.[N].dimension.l3_id
    string    Business object ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].id
    string    ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].name
    string    Level name.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].id
    string    ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].hierarchies_id
    string    Level ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr_id
    string    Attribute ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].level
    integer    Indicates the layer.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr_name_en
    string    Referenced attribute code.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr_name_ch
    string    Referenced attribute name, which is read-only.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attr_ids.[N]
    array<string>    Details attribute ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attr_name_ens.[N]
    array<string>    Details attribute in English.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attr_name_chs.[N]
    array<string>    Details attribute in Chinese, which is read-only.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.id
    string    ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.dimension_id
    string    Dimension ID, which is a read-only string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.code_table_field_id
    string    Lookup table attribute ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.name_en
    string    Field name.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.name_ch
    string    Service attribute.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.description
    string    Description.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.create_by
    string    Creator.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.data_type
    string    Field type
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.is_biz_primary
    boolean    Indicates whether it is a service primary key.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.is_partition_key
    boolean    Indicates whether to partition.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.ordinal
    integer    Sequence number.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.not_null
    boolean    Indicates whether the value is empty.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].id
    string    ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].biz_type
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
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].result_description
    string    Result description.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].id
    string    Security level ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].name
    string    Confidentiality name.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_info
    string    Business object information.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.alias
    string    Alias
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].id
    string    ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].dimension_id
    string    Dimension ID, which is a read-only string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].code_table_field_id
    string    Lookup table attribute ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].name_en
    string    Field name.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].name_ch
    string    Service attribute.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].description
    string    Description.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].create_by
    string    Creator.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].data_type
    string    Field type
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].is_biz_primary
    boolean    Indicates whether it is a service primary key.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].is_partition_key
    boolean    Indicates whether to partition.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].not_null
    boolean    Indicates whether the value is empty.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].id
    string    ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].biz_type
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
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].result_description
    string    Result description.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].id
    string    Security level ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].name
    string    Confidentiality name.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_info
    string    Business object information.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].alias
    string    Alias
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].create_by
    string    Creator.
  data.value.records.[N].table_attributes.[N].dimension.hierarchies.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].table_attributes.[N].dimension.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].table_attributes.[N].dimension.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.approval_info.id
    string    Application ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.approval_info.tenant_id
    string    Project ID. For details about how to obtain the project ID, see the API path parameter project_id.
  data.value.records.[N].table_attributes.[N].dimension.approval_info.name_ch
    string    Chinese name of a service.
  data.value.records.[N].table_attributes.[N].dimension.approval_info.name_en
    string    English name of a service.
  data.value.records.[N].table_attributes.[N].dimension.approval_info.biz_id
    string    Business ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.approval_info.biz_type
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
  data.value.records.[N].table_attributes.[N].dimension.approval_info.biz_info
    string    Serialized service details. The type is string.
  data.value.records.[N].table_attributes.[N].dimension.approval_info.biz_info_obj
    object    Service details. The type is object.
  data.value.records.[N].table_attributes.[N].dimension.approval_info.biz_version
    integer    Service version.
  data.value.records.[N].table_attributes.[N].dimension.approval_info.biz_status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].table_attributes.[N].dimension.approval_info.approval_status
    string    Service approval status. This parameter is read-only.
    Options:
    - DEVELOPING: being reviewed
    - APPROVED: approved
    - REJECT: rejected
    - WITHDREW: approval cancellation
  data.value.records.[N].table_attributes.[N].dimension.approval_info.approval_type
    string    Service review type.
    Options:
    - PUBLISH: released
    - OFFLINE: offline
  data.value.records.[N].table_attributes.[N].dimension.approval_info.submit_time
    string    Submitted At
  data.value.records.[N].table_attributes.[N].dimension.approval_info.create_by
    string    Creator.
  data.value.records.[N].table_attributes.[N].dimension.approval_info.l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.records.[N].table_attributes.[N].dimension.approval_info.l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].table_attributes.[N].dimension.approval_info.l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].table_attributes.[N].dimension.approval_info.approval_time
    string    Review time.
  data.value.records.[N].table_attributes.[N].dimension.approval_info.approver
    string    Reviewer.
  data.value.records.[N].table_attributes.[N].dimension.approval_info.email
    string    Email address of the reviewer.
  data.value.records.[N].table_attributes.[N].dimension.approval_info.msg
    string    Review information.
  data.value.records.[N].table_attributes.[N].dimension.approval_info.directory_path
    string    Directory tree.
  data.value.records.[N].table_attributes.[N].dimension.new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.new_biz.biz_type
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
  data.value.records.[N].table_attributes.[N].dimension.new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.new_biz.biz_info
    string    Business object information.
  data.value.records.[N].table_attributes.[N].dimension.new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].table_attributes.[N].dimension.new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].table_attributes.[N].dimension.new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.records.[N].table_attributes.[N].dimension.l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].table_attributes.[N].dimension.l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].id
    string    ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].dimension_id
    string    Dimension ID, which is a read-only string
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].code_table_field_id
    string    Lookup table attribute ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].name_en
    string    Field name.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].name_ch
    string    Service attribute.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].description
    string    Description.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].create_by
    string    Creator.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].data_type
    string    Field type
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].data_type_extend
    string    Extended field of the data type.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].is_biz_primary
    boolean    Indicates whether it is a service primary key.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].is_partition_key
    boolean    Indicates whether to partition.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].ordinal
    integer    Sequence number.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].not_null
    boolean    Indicates whether the value is empty.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].quality_infos.[N].id
    string    ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].quality_infos.[N].biz_type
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
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].quality_infos.[N].result_description
    string    Result description.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].secrecy_levels.[N].id
    string    Security level ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].secrecy_levels.[N].name
    string    Confidentiality name.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].secrecy_levels.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.biz_info
    string    Business object information.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].secrecy_levels.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].alias
    string    Alias
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].table_attributes.[N].dimension.attributes.[N].self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].id
    string    ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].name
    string    Name.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].description
    string    Description.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].target_table_id
    string    Destination table ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].src_model_id
    string    ID of the relational model for the source table. The value is a string.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].src_model_name
    string    Source model name.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].view_text
    string    Source of the collected view. The dws view is used reversely.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].target_table_name
    string    Name of the destination table.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].details.[N].id
    string    ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].details.[N].mapping_id
    string    Name.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].details.[N].target_attr_id
    string    ID of the destination attribute, which is a string
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].details.[N].target_attr_name
    string    Sort by destination field.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].details.[N].src_table_ids
    string    Source table ID.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].details.[N].src_table_names.[N]
    array<string>    Source table name array, which is read-only.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].details.[N].src_table_db_names.[N]
    array<string>    Database name array of the source table. This parameter is read-only.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].details.[N].src_table_model_ids.[N]
    array<string>    IDs of the relational models for the source tables. The value is a read-only string.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].details.[N].src_table_id_list.[N]
    array<string>    IDs of source tables. The value is a read-only string.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].details.[N].src_attr_ids
    string    ID of a field in the source table.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].details.[N].src_attr_names.[N]
    array<string>    Array of field names in the source table. This parameter is read-only.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].details.[N].src_attr_id_list.[N]
    array<string>    IDs of the source table attributes. The value is a read-only string.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].details.[N].remark
    string    Description.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].details.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].details.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].details.[N].create_by
    string    Creator.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].details.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].details.[N].target_attr
    object    Target attribute.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].source_tables.[N].table1_id
    string    Table 1 ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].source_tables.[N].table2_id
    string    Table 2 ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].source_tables.[N].table1_name
    string    Name of table 1.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].source_tables.[N].table2_name
    string    Name of table 2.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].source_tables.[N].join_type
    string    Association type.
    Options:
    - LEFT: left outer join
    - RIGHT: right outer join
    - INNER: inner join
    - FULL: full connection
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].source_tables.[N].join_fields.[N].field1_id
    string    Attribute 1 ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].source_tables.[N].join_fields.[N].field2_id
    string    Attribute 2 ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].source_tables.[N].join_fields.[N].field1_name
    string    Name of attribute 1.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].source_tables.[N].join_fields.[N].field2_name
    string    Name of attribute 2.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].source_fields.[N].target_field_id
    string    ID of the target field, which is a field in the current table. The ID is a string.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].source_fields.[N].target_field_name
    string    Target field code.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].source_fields.[N].field_ids
    string    Source field ID. Use commas (,) to separate multiple IDs.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].source_fields.[N].transform_expression
    string    Conversion expression.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].source_fields.[N].field_names.[N]
    array<string>    List of source field names.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].source_fields.[N].changed
    boolean    Indicates whether a field is changed.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].create_time
    string    Creation time. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].update_time
    string    Update time. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].create_by
    string    Creator.
  data.value.records.[N].table_attributes.[N].dimension.mappings.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].table_attributes.[N].dimension.datasource.id
    string    ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.datasource.biz_id
    string    Business object information, which is a string
  data.value.records.[N].table_attributes.[N].dimension.datasource.biz_type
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
  data.value.records.[N].table_attributes.[N].dimension.datasource.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.records.[N].table_attributes.[N].dimension.datasource.dw_id
    string    Data connection ID.
  data.value.records.[N].table_attributes.[N].dimension.datasource.dw_name
    string    Data connection name, which is read-only.
  data.value.records.[N].table_attributes.[N].dimension.datasource.db_name
    string    Indicates the database name.
  data.value.records.[N].table_attributes.[N].dimension.datasource.queue_name
    string    Queue required for executing SQL statements through the DLI data connection. This parameter is mandatory when the data connection type is DLI.
  data.value.records.[N].table_attributes.[N].dimension.datasource.schema
    string    Required by the DWS type.
  data.value.records.[N].table_attributes.[N].dimension.owner
    string    Asset owner, which is mandatory for creating or updating an asset
  data.value.records.[N].table_attributes.[N].dimension.obs_location
    string    Foreign Table Path
  data.value.records.[N].table_attributes.[N].dimension.table_type
    string    Table type
  data.value.records.[N].table_attributes.[N].dimension.distribute
    string    DISTRIBUTE BY [HASH(column)|REPLICATION].
    Options:
    - HASH: Hashes specified columns and distributes data to specified DNs through mapping.
    - REPLICATION: Each row in the table exists on all DNs, that is, each DN has complete table data.
  data.value.records.[N].table_attributes.[N].dimension.distribute_column
    string    DISTRIBUTE BY HASH column.
  data.value.records.[N].table_attributes.[N].dimension.alias
    string    Alias
  data.value.records.[N].table_attributes.[N].dimension.self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].table_attributes.[N].dimension.self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].table_attributes.[N].dimension.self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].table_attributes.[N].dimension.self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].table_attributes.[N].dimension.configs
    string    Other Configurations
  data.value.records.[N].table_attributes.[N].dimension.dev_version
    string    Development environment version, which is a read-only string
  data.value.records.[N].table_attributes.[N].dimension.prod_version
    string    Production environment version, which is a read-only string
  data.value.records.[N].table_attributes.[N].dimension.dev_version_name
    string    Version name of the development environment, which is read-only
  data.value.records.[N].table_attributes.[N].dimension.prod_version_name
    string    Version name of the production environment, which is read-only
  data.value.records.[N].table_attributes.[N].dimension.env_type
    string    Type of the development and production environment.
    Options:
    - INVALID_TYPE: invalid environment
    - DEV_TYPE: development environment
    - PROD_TYPE: production environment
    - DEV_PROD_TYPE: development and production environment
  data.value.records.[N].table_attributes.[N].dimension.model_id
    string    Model ID
  data.value.records.[N].table_attributes.[N].dimension.model.id
    string    ID, which is a string
  data.value.records.[N].table_attributes.[N].dimension.model.name
    string    Name of the workspace.
  data.value.records.[N].table_attributes.[N].dimension.model.description
    string    Description.
  data.value.records.[N].table_attributes.[N].dimension.model.is_physical
    boolean    Indicates whether a table is a physical table.
  data.value.records.[N].table_attributes.[N].dimension.model.frequent
    boolean    Indicates whether it is commonly used.
  data.value.records.[N].table_attributes.[N].dimension.model.top
    boolean    Hierarchical governance.
  data.value.records.[N].table_attributes.[N].dimension.model.level
    string    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  data.value.records.[N].table_attributes.[N].dimension.model.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.records.[N].table_attributes.[N].dimension.model.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.model.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].dimension.model.create_by
    string    Creator.
  data.value.records.[N].table_attributes.[N].dimension.model.update_by
    string    Person who updates the information.
  data.value.records.[N].table_attributes.[N].dimension.model.type
    string    Defines the workspace type enumeration.
    Options:
    - THIRD_NF: relational modeling
    - DIMENSION: dimensional modeling
  data.value.records.[N].table_attributes.[N].dimension.model.biz_catalog_ids
    string    {"l1Ids":[],"l2Ids":[],"l3Ids":[]}: ID list of associated service catalogs.
  data.value.records.[N].table_attributes.[N].dimension.model.databases.[N]
    array<string>    Array of database names.
  data.value.records.[N].table_attributes.[N].dimension.model.table_model_prefix
    string    Model verification prefix. The value contains a maximum of 100 characters, including digits, letters, and underscores (_), and starts with a letter.
  data.value.records.[N].table_attributes.[N].is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.records.[N].table_attributes.[N].is_partition_key
    boolean    Indicates whether the key is a partition key.
  data.value.records.[N].table_attributes.[N].is_foreign_key
    boolean    Indicates whether the key is a foreign key. This parameter is read-only.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].id
    string    ID of the security level associated with the attribute. The ID is a string.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].secrecyLevel_id
    string    Security level ID, which is a string
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].secrecyLevel_name
    string    Security level name.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].biz_id
    string    Business object ID, which is a string
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].biz_type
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
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].update_by
    string    Updater.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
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
  data.value.records.[N].table_attributes.[N].name_en
    string    English name of the user.
  data.value.records.[N].table_attributes.[N].name_ch
    string    Chinese name.
  data.value.records.[N].table_attributes.[N].not_null
    boolean    Indicates whether the value is empty.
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
  data.value.records.[N].table_attributes.[N].self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].table_attributes.[N].self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].table_attributes.[N].self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].table_attributes.[N].self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].configs
    string    Other Configurations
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
  data.value.records.[N].quality_id
    string    Quality ID, which is a string
  data.value.records.[N].alias
    string    Alias
  data.value.records.[N].self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.records.[N].obs_location
    string    Foreign Table Path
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
  data.value.records.[N].secrecy_levels.[N].id
    string    Security level ID, which is a string
  data.value.records.[N].secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.records.[N].secrecy_levels.[N].name
    string    Confidentiality name.
  data.value.records.[N].secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.records.[N].secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.records.[N].secrecy_levels.[N].create_by
    string    Creator.
  data.value.records.[N].secrecy_levels.[N].update_by
    string    Person who updates the information.
  data.value.records.[N].secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].secrecy_levels.[N].new_biz.id
    string    Field ID, which is a string
  data.value.records.[N].secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].secrecy_levels.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.records.[N].secrecy_levels.[N].new_biz.biz_info
    string    Business object information.
  data.value.records.[N].secrecy_levels.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].secrecy_levels.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.records.[N].secrecy_levels.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].secrecy_levels.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": {
      "records": [
        {
          "alias": "string",
          "approval_info": {
            "approval_status": "DEVELOPING",
            "approval_time": "2021-08-09T10:45:53+08:00",
            "approval_type": "PUBLISH",
            "approver": "user_abc",
            "biz_id": "767881541136298009",
            "biz_info": "{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1622188710000,\"l3Id\":\"767858832775983104\",\"l2Id\":\"767858832750817280\",\"alias\":null,\"extendInfo\":\"{\\\"columnTag\\\":\\\" \\\",\\\"tableTag\\\":\\\" \\\",\\\"dirtyOutDatabase\\\":\\\"\\\",\\\"dirtyOutPrefix\\\":\\\"\\\",\\\"dirtyOutSuffix\\\":\\\"\\\",\\\"dirtyOutSwitch\\\":\\\"false\\\"}\",\"id\":\"767881541136298009\",\"description\":\"bnvdxcf\",\"tenantId\":\"62099355b894428e8916573ae635f1f9-workspace-81925a12ee4641f695d2f8d0112b33a4\",\"tbName\":\"dwi_taxi_trip_data\",\"tbLogicName\":\"Standard trip data\",\"owner\":\"CLOUDBU_TIXA_DATA\",\"queueName\":\"default\",\"schema\":\"\",\"dbName\":\"autotest\",\"distribute\":null,\"distributeColumn\":null,\"dwId\":\"8a94804c753782fb017540fdd3d1001a\",\"dwName\":\"dws\",\"dwType\":\"DWS\",\"physicalTable\":\"CREATE_SUCCESS\",\"technicalAsset\":\"UPDATE_SUCCESS\",\"businessAsset\":\"UPDATE_SUCCESS\",\"metaDataLink\":\"UPDATE_SUCCESS\",\"dataQuality\":\"UPDATE_SUCCESS\",\"dlfTask\":\"NO_NEED\",\"summaryStatus\":\"SUMMARY_SUCCESS\",\"publishToDlm\":null,\"apiId\":null,\"tbLogicGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"tbGuid\":\"461539cc-9e0c-43e0-ae03-947f2b325d4a\",\"tbId\":\"NativeTable-8a94804c753782fb017540fdd3d1001a-autotest-dwi_taxi_trip_data\",\"partitionConf\":\"\",\"qualityOwner\":null,\"qualityId\":\"791335443617796097\",\"useRecentlyPartition\":false,\"reversed\":null,\"dirtyOutSwitch\":false,\"dirtyOutDatabase\":\"\",\"dirtyOutPrefix\":\"\",\"dirtyOutSuffix\":\"\",\"dlfTaskId\":null,\"selfDefinedFields\":null,\"scheduleTime\":null,\"modelId\":\"767857927888449536\",\"parentTableId\":null,\"parentTableName\":null,\"parentTableCode\":null,\"logicTbName\":\"Standard trip data\",\"logicTbGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"logicTbId\":null,\"bizCatalogId\":\"767858832775983104\",\"bizCatalogGuid\":null,\"catalogPath\":\"{\\\"l1Id\\\":\\\"767858832738234368\\\",\\\"l2Id\\\":\\\"767858832750817280\\\",\\\"l3Id\\\":\\\"767858832775983104\\\",\\\"l4Id\\\":\\\"\\\",\\\"l5Id\\\":\\\"\\\",\\\"l6Id\\\":\\\"\\\",\\\"l7Id\\\":\\\"\\\"}\",\"secretType\":\"PUBLIC\",\"tableType\":\"MANAGED\",\"dataFormat\":\"Parquet\",\"configs\":\"{}\",\"obsBucket\":null,\"obsLocation\":null,\"approval\":null,\"tags\":[],\"attributes\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136297993\",\"nameEn\":\"vendor_id\",\"nameCh\":\"Vendor ID\",\"description\":null,\"obsLocation\":\"Vendor ID\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":1,\"tableModelId\":null,\"standRowId\":\"767881011295039488\",\"standRowName\":\"Vendor\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298028\",\"nameEn\":\"tpep_pickup_datetime\",\"nameCh\":\"Pickup time\",\"description\":null,\"obsLocation\":\"Pickup time\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":2,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298063\",\"nameEn\":\"tpep_dropoff_datetime\",\"nameCh\":\"Drop-off time\",\"description\":null,\"obsLocation\":\"Drop-off time\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":3,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298098\",\"nameEn\":\"passenger_count\",\"nameCh\":\"Number of passengers\",\"description\":null,\"obsLocation\":\"Number of passengers\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":4,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"ei_dlf_l00341563\",\"updateBy\":\"ei_dlf_l00341563\",\"createTime\":1622274591202,\"updateTime\":1622274591202,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"846326339438075904\",\"tableId\":\"767881541136298009\",\"attrId\":\"767881541136298098\",\"bizType\":\"TABLE_MODEL_ATTRIBUTE\",\"tenantId\":null,\"dataQualityId\":\"5\",\"dataQualityName\":\"Field with a null value\",\"alertConf\":\"${3}\u003e0.5\",\"resultDescription\":\"Number of rows with a null value : ${1}, Total number of rows : ${2}, Null value rate : ${3}\",\"extendInfo\":null,\"codeTableInfo\":null,\"expression\":null,\"fromStandard\":null,\"showControl\":0,\"nameEn\":\"Field with a null value\",\"nameCh\":\"Field with a null value\",\"status\":null,\"lastL2Id\":null}],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492318\",\"nameEn\":\"trip_distance\",\"nameCh\":\"Trip distance\",\"description\":null,\"obsLocation\":\"Trip distance\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":5,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492353\",\"nameEn\":\"rate_code_id\",\"nameCh\":\"Rate code ID\",\"description\":null,\"obsLocation\":\"Rate code ID\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":6,\"tableModelId\":null,\"standRowId\":\"767881010837860352\",\"standRowName\":\"Rate code ID\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492388\",\"nameEn\":\"store_fwd_flag\",\"nameCh\":\"Storage forwarding flag\",\"description\":null,\"obsLocation\":\"Storage forwarding flag\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":7,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492423\",\"nameEn\":\"pu_location_id\",\"nameCh\":\"Pickup location\",\"description\":null,\"obsLocation\":\"Pickup location\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":8,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686621\",\"nameEn\":\"do_location_id\",\"nameCh\":\"Drop-off location\",\"description\":null,\"obsLocation\":\"Drop-off location\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":9,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686656\",\"nameEn\":\"payment_type\",\"nameCh\":\"Payment type\",\"description\":null,\"obsLocation\":\"Payment type\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":10,\"tableModelId\":null,\"standRowId\":\"767881011072741376\",\"standRowName\":\"Payment method\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686691\",\"nameEn\":\"fare_amount\",\"nameCh\":\"Fare amount\",\"description\":null,\"obsLocation\":\"Fare amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":11,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686726\",\"nameEn\":\"extra\",\"nameCh\":\"Extra fee\",\"description\":null,\"obsLocation\":\"Extra fee\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":12,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880926\",\"nameEn\":\"mta_tax\",\"nameCh\":\"MTA tax\",\"description\":null,\"obsLocation\":\"MTA tax\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":13,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880961\",\"nameEn\":\"tip_amount\",\"nameCh\":\"Tip amount\",\"description\":null,\"obsLocation\":\"Tip amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":14,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880996\",\"nameEn\":\"tolls_amount\",\"nameCh\":\"Toll\",\"description\":null,\"obsLocation\":\"Toll\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":15,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148881031\",\"nameEn\":\"improvement_surcharge\",\"nameCh\":\"Improvement surcharge\",\"description\":null,\"obsLocation\":\"Improvement surcharge\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":16,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541153075209\",\"nameEn\":\"total_amount\",\"nameCh\":\"Total amount\",\"description\":null,\"obsLocation\":\"Total amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":17,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null}],\"relations\":[],\"reverseRelations\":[],\"mappings\":null,\"isPartition\":false,\"partition\":false,\"nameEn\":\"dwi_taxi_trip_data\",\"nameCh\":\"Standard trip data\",\"tagList\":[],\"lastL2Id\":\"767858832750817280\"}",
            "biz_info_obj": null,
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
          "attributes": [
            {
              "alias": "string",
              "attribute_type": "TABLE_MODE",
              "data_type": "string",
              "data_type_extend": "string",
              "description": "string",
              "dimension": {
                "alias": "string",
                "approval_info": {
                  "approval_status": "DEVELOPING",
                  "approval_time": "2021-08-09T10:45:53+08:00",
                  "approval_type": "PUBLISH",
                  "approver": "user_abc",
                  "biz_id": "767881541136298009",
                  "biz_info": "{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1622188710000,\"l3Id\":\"767858832775983104\",\"l2Id\":\"767858832750817280\",\"alias\":null,\"extendInfo\":\"{\\\"columnTag\\\":\\\" \\\",\\\"tableTag\\\":\\\" \\\",\\\"dirtyOutDatabase\\\":\\\"\\\",\\\"dirtyOutPrefix\\\":\\\"\\\",\\\"dirtyOutSuffix\\\":\\\"\\\",\\\"dirtyOutSwitch\\\":\\\"false\\\"}\",\"id\":\"767881541136298009\",\"description\":\"bnvdxcf\",\"tenantId\":\"62099355b894428e8916573ae635f1f9-workspace-81925a12ee4641f695d2f8d0112b33a4\",\"tbName\":\"dwi_taxi_trip_data\",\"tbLogicName\":\"Standard trip data\",\"owner\":\"CLOUDBU_TIXA_DATA\",\"queueName\":\"default\",\"schema\":\"\",\"dbName\":\"autotest\",\"distribute\":null,\"distributeColumn\":null,\"dwId\":\"8a94804c753782fb017540fdd3d1001a\",\"dwName\":\"dws\",\"dwType\":\"DWS\",\"physicalTable\":\"CREATE_SUCCESS\",\"technicalAsset\":\"UPDATE_SUCCESS\",\"businessAsset\":\"UPDATE_SUCCESS\",\"metaDataLink\":\"UPDATE_SUCCESS\",\"dataQuality\":\"UPDATE_SUCCESS\",\"dlfTask\":\"NO_NEED\",\"summaryStatus\":\"SUMMARY_SUCCESS\",\"publishToDlm\":null,\"apiId\":null,\"tbLogicGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"tbGuid\":\"461539cc-9e0c-43e0-ae03-947f2b325d4a\",\"tbId\":\"NativeTable-8a94804c753782fb017540fdd3d1001a-autotest-dwi_taxi_trip_data\",\"partitionConf\":\"\",\"qualityOwner\":null,\"qualityId\":\"791335443617796097\",\"useRecentlyPartition\":false,\"reversed\":null,\"dirtyOutSwitch\":false,\"dirtyOutDatabase\":\"\",\"dirtyOutPrefix\":\"\",\"dirtyOutSuffix\":\"\",\"dlfTaskId\":null,\"selfDefinedFields\":null,\"scheduleTime\":null,\"modelId\":\"767857927888449536\",\"parentTableId\":null,\"parentTableName\":null,\"parentTableCode\":null,\"logicTbName\":\"Standard trip data\",\"logicTbGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"logicTbId\":null,\"bizCatalogId\":\"767858832775983104\",\"bizCatalogGuid\":null,\"catalogPath\":\"{\\\"l1Id\\\":\\\"767858832738234368\\\",\\\"l2Id\\\":\\\"767858832750817280\\\",\\\"l3Id\\\":\\\"767858832775983104\\\",\\\"l4Id\\\":\\\"\\\",\\\"l5Id\\\":\\\"\\\",\\\"l6Id\\\":\\\"\\\",\\\"l7Id\\\":\\\"\\\"}\",\"secretType\":\"PUBLIC\",\"tableType\":\"MANAGED\",\"dataFormat\":\"Parquet\",\"configs\":\"{}\",\"obsBucket\":null,\"obsLocation\":null,\"approval\":null,\"tags\":[],\"attributes\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136297993\",\"nameEn\":\"vendor_id\",\"nameCh\":\"Vendor ID\",\"description\":null,\"obsLocation\":\"Vendor ID\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":1,\"tableModelId\":null,\"standRowId\":\"767881011295039488\",\"standRowName\":\"Vendor\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298028\",\"nameEn\":\"tpep_pickup_datetime\",\"nameCh\":\"Pickup time\",\"description\":null,\"obsLocation\":\"Pickup time\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":2,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298063\",\"nameEn\":\"tpep_dropoff_datetime\",\"nameCh\":\"Drop-off time\",\"description\":null,\"obsLocation\":\"Drop-off time\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":3,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298098\",\"nameEn\":\"passenger_count\",\"nameCh\":\"Number of passengers\",\"description\":null,\"obsLocation\":\"Number of passengers\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":4,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"ei_dlf_l00341563\",\"updateBy\":\"ei_dlf_l00341563\",\"createTime\":1622274591202,\"updateTime\":1622274591202,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"846326339438075904\",\"tableId\":\"767881541136298009\",\"attrId\":\"767881541136298098\",\"bizType\":\"TABLE_MODEL_ATTRIBUTE\",\"tenantId\":null,\"dataQualityId\":\"5\",\"dataQualityName\":\"Field with a null value\",\"alertConf\":\"${3}\u003e0.5\",\"resultDescription\":\"Number of rows with a null value : ${1}, Total number of rows : ${2}, Null value rate : ${3}\",\"extendInfo\":null,\"codeTableInfo\":null,\"expression\":null,\"fromStandard\":null,\"showControl\":0,\"nameEn\":\"Field with a null value\",\"nameCh\":\"Field with a null value\",\"status\":null,\"lastL2Id\":null}],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492318\",\"nameEn\":\"trip_distance\",\"nameCh\":\"Trip distance\",\"description\":null,\"obsLocation\":\"Trip distance\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":5,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492353\",\"nameEn\":\"rate_code_id\",\"nameCh\":\"Rate code ID\",\"description\":null,\"obsLocation\":\"Rate code ID\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":6,\"tableModelId\":null,\"standRowId\":\"767881010837860352\",\"standRowName\":\"Rate code ID\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492388\",\"nameEn\":\"store_fwd_flag\",\"nameCh\":\"Storage forwarding flag\",\"description\":null,\"obsLocation\":\"Storage forwarding flag\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":7,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492423\",\"nameEn\":\"pu_location_id\",\"nameCh\":\"Pickup location\",\"description\":null,\"obsLocation\":\"Pickup location\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":8,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686621\",\"nameEn\":\"do_location_id\",\"nameCh\":\"Drop-off location\",\"description\":null,\"obsLocation\":\"Drop-off location\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":9,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686656\",\"nameEn\":\"payment_type\",\"nameCh\":\"Payment type\",\"description\":null,\"obsLocation\":\"Payment type\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":10,\"tableModelId\":null,\"standRowId\":\"767881011072741376\",\"standRowName\":\"Payment method\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686691\",\"nameEn\":\"fare_amount\",\"nameCh\":\"Fare amount\",\"description\":null,\"obsLocation\":\"Fare amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":11,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686726\",\"nameEn\":\"extra\",\"nameCh\":\"Extra fee\",\"description\":null,\"obsLocation\":\"Extra fee\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":12,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880926\",\"nameEn\":\"mta_tax\",\"nameCh\":\"MTA tax\",\"description\":null,\"obsLocation\":\"MTA tax\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":13,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880961\",\"nameEn\":\"tip_amount\",\"nameCh\":\"Tip amount\",\"description\":null,\"obsLocation\":\"Tip amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":14,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880996\",\"nameEn\":\"tolls_amount\",\"nameCh\":\"Toll\",\"description\":null,\"obsLocation\":\"Toll\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":15,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148881031\",\"nameEn\":\"improvement_surcharge\",\"nameCh\":\"Improvement surcharge\",\"description\":null,\"obsLocation\":\"Improvement surcharge\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":16,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541153075209\",\"nameEn\":\"total_amount\",\"nameCh\":\"Total amount\",\"description\":null,\"obsLocation\":\"Total amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":17,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null}],\"relations\":[],\"reverseRelations\":[],\"mappings\":null,\"isPartition\":false,\"partition\":false,\"nameEn\":\"dwi_taxi_trip_data\",\"nameCh\":\"Standard trip data\",\"tagList\":[],\"lastL2Id\":\"767858832750817280\"}",
                  "biz_info_obj": null,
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
                "attributes": [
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
                "code_table": {
                  "code_table_fields": [
                    {
                      "code_table_field_values": [],
                      "data_type": "STRING",
                      "description": "",
                      "name_ch": "Message",
                      "name_en": "code",
                      "ordinal": 1
                    },
                    {
                      "code_table_field_values": [],
                      "data_type": "STRING",
                      "description": "",
                      "name_ch": "Value",
                      "name_en": "value",
                      "ordinal": 2
                    }
                  ],
                  "description": "",
                  "directory_id": "793889572823142400",
                  "name_ch": "demo",
                  "name_en": "demo",
                  "tb_version": 0
                },
                "code_table_id": "string",
                "configs": "string",
                "create_by": "string",
                "create_time": "string",
                "datasource": {
                  "biz_id": "string",
                  "biz_type": "TABLE_MODE",
                  "db_name": "string",
                  "dw_id": "string",
                  "dw_name": "string",
                  "dw_type": "MRS_HIVE",
                  "id": "string",
                  "queue_name": "string",
                  "schema": "string"
                },
                "description": "string",
                "dev_version": "string",
                "dev_version_name": "string",
                "dimension_type": "COMMON",
                "distribute": "HASH",
                "distribute_column": "string",
                "env_type": "INVALID_TYPE",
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
                          "string"
                        ],
                        "detail_attr_name_chs": [
                          "string"
                        ],
                        "detail_attr_name_ens": [
                          "string"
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
                "id": "string",
                "l1": "Urban traffic",
                "l1_id": "string",
                "l2": "Trip Record",
                "l2_id": "873232716601204736",
                "l3": "stand_stroke",
                "l3_id": "string",
                "mappings": [
                  {
                    "create_by": "string",
                    "create_time": "string",
                    "description": "string",
                    "details": [
                      {
                        "create_by": "string",
                        "create_time": "string",
                        "id": "string",
                        "mapping_id": "string",
                        "remark": "string",
                        "src_attr_id_list": [
                          "string"
                        ],
                        "src_attr_ids": "string",
                        "src_attr_names": [
                          "string"
                        ],
                        "src_table_db_names": [
                          "string"
                        ],
                        "src_table_id_list": [
                          "string"
                        ],
                        "src_table_ids": "string",
                        "src_table_model_ids": [
                          "string"
                        ],
                        "src_table_names": [
                          "string"
                        ],
                        "target_attr": {},
                        "target_attr_id": "string",
                        "target_attr_name": "string",
                        "update_by": "string",
                        "update_time": "string"
                      }
                    ],
                    "id": "string",
                    "name": "string",
                    "source_fields": [
                      {
                        "changed": true,
                        "field_ids": "string",
                        "field_names": [
                          "string"
                        ],
                        "target_field_id": "string",
                        "target_field_name": "string",
                        "transform_expression": "string"
                      }
                    ],
                    "source_tables": [
                      {
                        "join_fields": [
                          {
                            "field1_id": "string",
                            "field1_name": "string",
                            "field2_id": "string",
                            "field2_name": "string"
                          }
                        ],
                        "join_type": "LEFT",
                        "table1_id": "string",
                        "table1_name": "string",
                        "table2_id": "string",
                        "table2_name": "string"
                      }
                    ],
                    "src_model_id": "string",
                    "src_model_name": "string",
                    "target_table_id": "string",
                    "target_table_name": "string",
                    "update_by": "string",
                    "update_time": "string",
                    "view_text": "string"
                  }
                ],
                "model": {
                  "biz_catalog_ids": null,
                  "create_by": "ei_dgc",
                  "create_time": "2022-03-16T15:06:59.333+08:00",
                  "databases": null,
                  "description": "this is an example.",
                  "dw_type": "UNSPECIFIED",
                  "frequent": false,
                  "id": "953670725619867648",
                  "is_physical": false,
                  "level": null,
                  "name": "test",
                  "top": true,
                  "type": "THIRD_NF",
                  "update_by": "ei_dgc",
                  "update_time": "2022-03-16T15:06:59.333+08:00"
                },
                "model_id": "string",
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
                "obs_location": "string",
                "owner": "string",
                "prod_version": "string",
                "prod_version_name": "string",
                "self_defined_fields": [
                  {
                    "fd_name_ch": "string",
                    "fd_name_en": "string",
                    "fd_value": "string",
                    "not_null": true
                  }
                ],
                "status": "PUBLISHED",
                "table_type": "string",
                "update_by": "string",
                "update_time": "string"
              },
              "dimension_attr_id": "string",
              "dimension_id": "string",
              "domain_type": "NUMBER",
              "fact_logic_table_id": "string",
              "id": "string",
              "is_foreign_key": true,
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
              "role": "string",
              "secrecy_levels": [
                {
                  "biz_id": "string",
                  "biz_type": "TABLE_MODE",
                  "create_by": "string",
                  "create_time": "string",
                  "description": "string",
                  "id": "string",
                  "secrecyLevel_id": "string",
                  "secrecyLevel_name": "string",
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
              "stand_row_name": "string"
            }
          ],
          "business_asset": "CREATE_SUCCESS",
          "configs": "string",
          "create_by": "string",
          "create_time": "string",
          "data_quality": "CREATE_SUCCESS",
          "db_name": "string",
          "description": "string",
          "dev_physical_table": "CREATE_SUCCESS",
          "dev_version": "string",
          "dev_version_name": "string",
          "dim_table_ids": [
            "string"
          ],
          "dimensions": [
            {
              "alias": "string",
              "attribute_type": "TABLE_MODE",
              "data_type": "string",
              "data_type_extend": "string",
              "description": "string",
              "dimension": {
                "alias": "string",
                "approval_info": {
                  "approval_status": "DEVELOPING",
                  "approval_time": "2021-08-09T10:45:53+08:00",
                  "approval_type": "PUBLISH",
                  "approver": "user_abc",
                  "biz_id": "767881541136298009",
                  "biz_info": "{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1622188710000,\"l3Id\":\"767858832775983104\",\"l2Id\":\"767858832750817280\",\"alias\":null,\"extendInfo\":\"{\\\"columnTag\\\":\\\" \\\",\\\"tableTag\\\":\\\" \\\",\\\"dirtyOutDatabase\\\":\\\"\\\",\\\"dirtyOutPrefix\\\":\\\"\\\",\\\"dirtyOutSuffix\\\":\\\"\\\",\\\"dirtyOutSwitch\\\":\\\"false\\\"}\",\"id\":\"767881541136298009\",\"description\":\"bnvdxcf\",\"tenantId\":\"62099355b894428e8916573ae635f1f9-workspace-81925a12ee4641f695d2f8d0112b33a4\",\"tbName\":\"dwi_taxi_trip_data\",\"tbLogicName\":\"Standard trip data\",\"owner\":\"CLOUDBU_TIXA_DATA\",\"queueName\":\"default\",\"schema\":\"\",\"dbName\":\"autotest\",\"distribute\":null,\"distributeColumn\":null,\"dwId\":\"8a94804c753782fb017540fdd3d1001a\",\"dwName\":\"dws\",\"dwType\":\"DWS\",\"physicalTable\":\"CREATE_SUCCESS\",\"technicalAsset\":\"UPDATE_SUCCESS\",\"businessAsset\":\"UPDATE_SUCCESS\",\"metaDataLink\":\"UPDATE_SUCCESS\",\"dataQuality\":\"UPDATE_SUCCESS\",\"dlfTask\":\"NO_NEED\",\"summaryStatus\":\"SUMMARY_SUCCESS\",\"publishToDlm\":null,\"apiId\":null,\"tbLogicGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"tbGuid\":\"461539cc-9e0c-43e0-ae03-947f2b325d4a\",\"tbId\":\"NativeTable-8a94804c753782fb017540fdd3d1001a-autotest-dwi_taxi_trip_data\",\"partitionConf\":\"\",\"qualityOwner\":null,\"qualityId\":\"791335443617796097\",\"useRecentlyPartition\":false,\"reversed\":null,\"dirtyOutSwitch\":false,\"dirtyOutDatabase\":\"\",\"dirtyOutPrefix\":\"\",\"dirtyOutSuffix\":\"\",\"dlfTaskId\":null,\"selfDefinedFields\":null,\"scheduleTime\":null,\"modelId\":\"767857927888449536\",\"parentTableId\":null,\"parentTableName\":null,\"parentTableCode\":null,\"logicTbName\":\"Standard trip data\",\"logicTbGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"logicTbId\":null,\"bizCatalogId\":\"767858832775983104\",\"bizCatalogGuid\":null,\"catalogPath\":\"{\\\"l1Id\\\":\\\"767858832738234368\\\",\\\"l2Id\\\":\\\"767858832750817280\\\",\\\"l3Id\\\":\\\"767858832775983104\\\",\\\"l4Id\\\":\\\"\\\",\\\"l5Id\\\":\\\"\\\",\\\"l6Id\\\":\\\"\\\",\\\"l7Id\\\":\\\"\\\"}\",\"secretType\":\"PUBLIC\",\"tableType\":\"MANAGED\",\"dataFormat\":\"Parquet\",\"configs\":\"{}\",\"obsBucket\":null,\"obsLocation\":null,\"approval\":null,\"tags\":[],\"attributes\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136297993\",\"nameEn\":\"vendor_id\",\"nameCh\":\"Vendor ID\",\"description\":null,\"obsLocation\":\"Vendor ID\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":1,\"tableModelId\":null,\"standRowId\":\"767881011295039488\",\"standRowName\":\"Vendor\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298028\",\"nameEn\":\"tpep_pickup_datetime\",\"nameCh\":\"Pickup time\",\"description\":null,\"obsLocation\":\"Pickup time\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":2,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298063\",\"nameEn\":\"tpep_dropoff_datetime\",\"nameCh\":\"Drop-off time\",\"description\":null,\"obsLocation\":\"Drop-off time\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":3,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298098\",\"nameEn\":\"passenger_count\",\"nameCh\":\"Number of passengers\",\"description\":null,\"obsLocation\":\"Number of passengers\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":4,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"ei_dlf_l00341563\",\"updateBy\":\"ei_dlf_l00341563\",\"createTime\":1622274591202,\"updateTime\":1622274591202,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"846326339438075904\",\"tableId\":\"767881541136298009\",\"attrId\":\"767881541136298098\",\"bizType\":\"TABLE_MODEL_ATTRIBUTE\",\"tenantId\":null,\"dataQualityId\":\"5\",\"dataQualityName\":\"Field with a null value\",\"alertConf\":\"${3}\u003e0.5\",\"resultDescription\":\"Number of rows with a null value : ${1}, Total number of rows : ${2}, Null value rate : ${3}\",\"extendInfo\":null,\"codeTableInfo\":null,\"expression\":null,\"fromStandard\":null,\"showControl\":0,\"nameEn\":\"Field with a null value\",\"nameCh\":\"Field with a null value\",\"status\":null,\"lastL2Id\":null}],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492318\",\"nameEn\":\"trip_distance\",\"nameCh\":\"Trip distance\",\"description\":null,\"obsLocation\":\"Trip distance\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":5,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492353\",\"nameEn\":\"rate_code_id\",\"nameCh\":\"Rate code ID\",\"description\":null,\"obsLocation\":\"Rate code ID\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":6,\"tableModelId\":null,\"standRowId\":\"767881010837860352\",\"standRowName\":\"Rate code ID\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492388\",\"nameEn\":\"store_fwd_flag\",\"nameCh\":\"Storage forwarding flag\",\"description\":null,\"obsLocation\":\"Storage forwarding flag\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":7,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492423\",\"nameEn\":\"pu_location_id\",\"nameCh\":\"Pickup location\",\"description\":null,\"obsLocation\":\"Pickup location\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":8,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686621\",\"nameEn\":\"do_location_id\",\"nameCh\":\"Drop-off location\",\"description\":null,\"obsLocation\":\"Drop-off location\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":9,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686656\",\"nameEn\":\"payment_type\",\"nameCh\":\"Payment type\",\"description\":null,\"obsLocation\":\"Payment type\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":10,\"tableModelId\":null,\"standRowId\":\"767881011072741376\",\"standRowName\":\"Payment method\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686691\",\"nameEn\":\"fare_amount\",\"nameCh\":\"Fare amount\",\"description\":null,\"obsLocation\":\"Fare amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":11,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686726\",\"nameEn\":\"extra\",\"nameCh\":\"Extra fee\",\"description\":null,\"obsLocation\":\"Extra fee\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":12,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880926\",\"nameEn\":\"mta_tax\",\"nameCh\":\"MTA tax\",\"description\":null,\"obsLocation\":\"MTA tax\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":13,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880961\",\"nameEn\":\"tip_amount\",\"nameCh\":\"Tip amount\",\"description\":null,\"obsLocation\":\"Tip amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":14,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880996\",\"nameEn\":\"tolls_amount\",\"nameCh\":\"Toll\",\"description\":null,\"obsLocation\":\"Toll\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":15,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148881031\",\"nameEn\":\"improvement_surcharge\",\"nameCh\":\"Improvement surcharge\",\"description\":null,\"obsLocation\":\"Improvement surcharge\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":16,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541153075209\",\"nameEn\":\"total_amount\",\"nameCh\":\"Total amount\",\"description\":null,\"obsLocation\":\"Total amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":17,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null}],\"relations\":[],\"reverseRelations\":[],\"mappings\":null,\"isPartition\":false,\"partition\":false,\"nameEn\":\"dwi_taxi_trip_data\",\"nameCh\":\"Standard trip data\",\"tagList\":[],\"lastL2Id\":\"767858832750817280\"}",
                  "biz_info_obj": null,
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
                "attributes": [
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
                "code_table": {
                  "code_table_fields": [
                    {
                      "code_table_field_values": [],
                      "data_type": "STRING",
                      "description": "",
                      "name_ch": "Message",
                      "name_en": "code",
                      "ordinal": 1
                    },
                    {
                      "code_table_field_values": [],
                      "data_type": "STRING",
                      "description": "",
                      "name_ch": "Value",
                      "name_en": "value",
                      "ordinal": 2
                    }
                  ],
                  "description": "",
                  "directory_id": "793889572823142400",
                  "name_ch": "demo",
                  "name_en": "demo",
                  "tb_version": 0
                },
                "code_table_id": "string",
                "configs": "string",
                "create_by": "string",
                "create_time": "string",
                "datasource": {
                  "biz_id": "string",
                  "biz_type": "TABLE_MODE",
                  "db_name": "string",
                  "dw_id": "string",
                  "dw_name": "string",
                  "dw_type": "MRS_HIVE",
                  "id": "string",
                  "queue_name": "string",
                  "schema": "string"
                },
                "description": "string",
                "dev_version": "string",
                "dev_version_name": "string",
                "dimension_type": "COMMON",
                "distribute": "HASH",
                "distribute_column": "string",
                "env_type": "INVALID_TYPE",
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
                          "string"
                        ],
                        "detail_attr_name_chs": [
                          "string"
                        ],
                        "detail_attr_name_ens": [
                          "string"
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
                "id": "string",
                "l1": "Urban traffic",
                "l1_id": "string",
                "l2": "Trip Record",
                "l2_id": "873232716601204736",
                "l3": "stand_stroke",
                "l3_id": "string",
                "mappings": [
                  {
                    "create_by": "string",
                    "create_time": "string",
                    "description": "string",
                    "details": [
                      {
                        "create_by": "string",
                        "create_time": "string",
                        "id": "string",
                        "mapping_id": "string",
                        "remark": "string",
                        "src_attr_id_list": [
                          "string"
                        ],
                        "src_attr_ids": "string",
                        "src_attr_names": [
                          "string"
                        ],
                        "src_table_db_names": [
                          "string"
                        ],
                        "src_table_id_list": [
                          "string"
                        ],
                        "src_table_ids": "string",
                        "src_table_model_ids": [
                          "string"
                        ],
                        "src_table_names": [
                          "string"
                        ],
                        "target_attr": {},
                        "target_attr_id": "string",
                        "target_attr_name": "string",
                        "update_by": "string",
                        "update_time": "string"
                      }
                    ],
                    "id": "string",
                    "name": "string",
                    "source_fields": [
                      {
                        "changed": true,
                        "field_ids": "string",
                        "field_names": [
                          "string"
                        ],
                        "target_field_id": "string",
                        "target_field_name": "string",
                        "transform_expression": "string"
                      }
                    ],
                    "source_tables": [
                      {
                        "join_fields": [
                          {
                            "field1_id": "string",
                            "field1_name": "string",
                            "field2_id": "string",
                            "field2_name": "string"
                          }
                        ],
                        "join_type": "LEFT",
                        "table1_id": "string",
                        "table1_name": "string",
                        "table2_id": "string",
                        "table2_name": "string"
                      }
                    ],
                    "src_model_id": "string",
                    "src_model_name": "string",
                    "target_table_id": "string",
                    "target_table_name": "string",
                    "update_by": "string",
                    "update_time": "string",
                    "view_text": "string"
                  }
                ],
                "model": {
                  "biz_catalog_ids": null,
                  "create_by": "ei_dgc",
                  "create_time": "2022-03-16T15:06:59.333+08:00",
                  "databases": null,
                  "description": "this is an example.",
                  "dw_type": "UNSPECIFIED",
                  "frequent": false,
                  "id": "953670725619867648",
                  "is_physical": false,
                  "level": null,
                  "name": "test",
                  "top": true,
                  "type": "THIRD_NF",
                  "update_by": "ei_dgc",
                  "update_time": "2022-03-16T15:06:59.333+08:00"
                },
                "model_id": "string",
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
                "obs_location": "string",
                "owner": "string",
                "prod_version": "string",
                "prod_version_name": "string",
                "self_defined_fields": [
                  {
                    "fd_name_ch": "string",
                    "fd_name_en": "string",
                    "fd_value": "string",
                    "not_null": true
                  }
                ],
                "status": "PUBLISHED",
                "table_type": "string",
                "update_by": "string",
                "update_time": "string"
              },
              "dimension_attr_id": "string",
              "dimension_id": "string",
              "domain_type": "NUMBER",
              "fact_logic_table_id": "string",
              "id": "string",
              "is_foreign_key": true,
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
              "role": "string",
              "secrecy_levels": [
                {
                  "biz_id": "string",
                  "biz_type": "TABLE_MODE",
                  "create_by": "string",
                  "create_time": "string",
                  "description": "string",
                  "id": "string",
                  "secrecyLevel_id": "string",
                  "secrecyLevel_name": "string",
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
              "stand_row_name": "string"
            }
          ],
          "dirty_out_database": "string",
          "dirty_out_prefix": "string",
          "dirty_out_suffix": "string",
          "dirty_out_switch": true,
          "distribute": "HASH",
          "distribute_column": "string",
          "dw_id": "string",
          "dw_name": "MRS_CONNECTION",
          "dw_type": "MRS_HIVE",
          "env_type": "INVALID_TYPE",
          "id": "string",
          "l1": "Urban traffic",
          "l1_id": "string",
          "l2": "Trip Record",
          "l2_id": "873232716601204736",
          "l3": "stand_stroke",
          "l3_id": "string",
          "mappings": [
            {
              "create_by": "string",
              "create_time": "string",
              "description": "string",
              "details": [
                {
                  "create_by": "string",
                  "create_time": "string",
                  "id": "string",
                  "mapping_id": "string",
                  "remark": "string",
                  "src_attr_id_list": [
                    "string"
                  ],
                  "src_attr_ids": "string",
                  "src_attr_names": [
                    "string"
                  ],
                  "src_table_db_names": [
                    "string"
                  ],
                  "src_table_id_list": [
                    "string"
                  ],
                  "src_table_ids": "string",
                  "src_table_model_ids": [
                    "string"
                  ],
                  "src_table_names": [
                    "string"
                  ],
                  "target_attr": {},
                  "target_attr_id": "string",
                  "target_attr_name": "string",
                  "update_by": "string",
                  "update_time": "string"
                }
              ],
              "id": "string",
              "name": "string",
              "source_fields": [
                {
                  "changed": true,
                  "field_ids": "string",
                  "field_names": [
                    "string"
                  ],
                  "target_field_id": "string",
                  "target_field_name": "string",
                  "transform_expression": "string"
                }
              ],
              "source_tables": [
                {
                  "join_fields": [
                    {
                      "field1_id": "string",
                      "field1_name": "string",
                      "field2_id": "string",
                      "field2_name": "string"
                    }
                  ],
                  "join_type": "LEFT",
                  "table1_id": "string",
                  "table1_name": "string",
                  "table2_id": "string",
                  "table2_name": "string"
                }
              ],
              "src_model_id": "string",
              "src_model_name": "string",
              "target_table_id": "string",
              "target_table_name": "string",
              "update_by": "string",
              "update_time": "string",
              "view_text": "string"
            }
          ],
          "measures": [
            {
              "alias": "string",
              "attribute_type": "TABLE_MODE",
              "data_type": "string",
              "data_type_extend": "string",
              "description": "string",
              "dimension": {
                "alias": "string",
                "approval_info": {
                  "approval_status": "DEVELOPING",
                  "approval_time": "2021-08-09T10:45:53+08:00",
                  "approval_type": "PUBLISH",
                  "approver": "user_abc",
                  "biz_id": "767881541136298009",
                  "biz_info": "{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1622188710000,\"l3Id\":\"767858832775983104\",\"l2Id\":\"767858832750817280\",\"alias\":null,\"extendInfo\":\"{\\\"columnTag\\\":\\\" \\\",\\\"tableTag\\\":\\\" \\\",\\\"dirtyOutDatabase\\\":\\\"\\\",\\\"dirtyOutPrefix\\\":\\\"\\\",\\\"dirtyOutSuffix\\\":\\\"\\\",\\\"dirtyOutSwitch\\\":\\\"false\\\"}\",\"id\":\"767881541136298009\",\"description\":\"bnvdxcf\",\"tenantId\":\"62099355b894428e8916573ae635f1f9-workspace-81925a12ee4641f695d2f8d0112b33a4\",\"tbName\":\"dwi_taxi_trip_data\",\"tbLogicName\":\"Standard trip data\",\"owner\":\"CLOUDBU_TIXA_DATA\",\"queueName\":\"default\",\"schema\":\"\",\"dbName\":\"autotest\",\"distribute\":null,\"distributeColumn\":null,\"dwId\":\"8a94804c753782fb017540fdd3d1001a\",\"dwName\":\"dws\",\"dwType\":\"DWS\",\"physicalTable\":\"CREATE_SUCCESS\",\"technicalAsset\":\"UPDATE_SUCCESS\",\"businessAsset\":\"UPDATE_SUCCESS\",\"metaDataLink\":\"UPDATE_SUCCESS\",\"dataQuality\":\"UPDATE_SUCCESS\",\"dlfTask\":\"NO_NEED\",\"summaryStatus\":\"SUMMARY_SUCCESS\",\"publishToDlm\":null,\"apiId\":null,\"tbLogicGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"tbGuid\":\"461539cc-9e0c-43e0-ae03-947f2b325d4a\",\"tbId\":\"NativeTable-8a94804c753782fb017540fdd3d1001a-autotest-dwi_taxi_trip_data\",\"partitionConf\":\"\",\"qualityOwner\":null,\"qualityId\":\"791335443617796097\",\"useRecentlyPartition\":false,\"reversed\":null,\"dirtyOutSwitch\":false,\"dirtyOutDatabase\":\"\",\"dirtyOutPrefix\":\"\",\"dirtyOutSuffix\":\"\",\"dlfTaskId\":null,\"selfDefinedFields\":null,\"scheduleTime\":null,\"modelId\":\"767857927888449536\",\"parentTableId\":null,\"parentTableName\":null,\"parentTableCode\":null,\"logicTbName\":\"Standard trip data\",\"logicTbGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"logicTbId\":null,\"bizCatalogId\":\"767858832775983104\",\"bizCatalogGuid\":null,\"catalogPath\":\"{\\\"l1Id\\\":\\\"767858832738234368\\\",\\\"l2Id\\\":\\\"767858832750817280\\\",\\\"l3Id\\\":\\\"767858832775983104\\\",\\\"l4Id\\\":\\\"\\\",\\\"l5Id\\\":\\\"\\\",\\\"l6Id\\\":\\\"\\\",\\\"l7Id\\\":\\\"\\\"}\",\"secretType\":\"PUBLIC\",\"tableType\":\"MANAGED\",\"dataFormat\":\"Parquet\",\"configs\":\"{}\",\"obsBucket\":null,\"obsLocation\":null,\"approval\":null,\"tags\":[],\"attributes\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136297993\",\"nameEn\":\"vendor_id\",\"nameCh\":\"Vendor ID\",\"description\":null,\"obsLocation\":\"Vendor ID\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":1,\"tableModelId\":null,\"standRowId\":\"767881011295039488\",\"standRowName\":\"Vendor\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298028\",\"nameEn\":\"tpep_pickup_datetime\",\"nameCh\":\"Pickup time\",\"description\":null,\"obsLocation\":\"Pickup time\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":2,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298063\",\"nameEn\":\"tpep_dropoff_datetime\",\"nameCh\":\"Drop-off time\",\"description\":null,\"obsLocation\":\"Drop-off time\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":3,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298098\",\"nameEn\":\"passenger_count\",\"nameCh\":\"Number of passengers\",\"description\":null,\"obsLocation\":\"Number of passengers\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":4,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"ei_dlf_l00341563\",\"updateBy\":\"ei_dlf_l00341563\",\"createTime\":1622274591202,\"updateTime\":1622274591202,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"846326339438075904\",\"tableId\":\"767881541136298009\",\"attrId\":\"767881541136298098\",\"bizType\":\"TABLE_MODEL_ATTRIBUTE\",\"tenantId\":null,\"dataQualityId\":\"5\",\"dataQualityName\":\"Field with a null value\",\"alertConf\":\"${3}\u003e0.5\",\"resultDescription\":\"Number of rows with a null value : ${1}, Total number of rows : ${2}, Null value rate : ${3}\",\"extendInfo\":null,\"codeTableInfo\":null,\"expression\":null,\"fromStandard\":null,\"showControl\":0,\"nameEn\":\"Field with a null value\",\"nameCh\":\"Field with a null value\",\"status\":null,\"lastL2Id\":null}],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492318\",\"nameEn\":\"trip_distance\",\"nameCh\":\"Trip distance\",\"description\":null,\"obsLocation\":\"Trip distance\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":5,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492353\",\"nameEn\":\"rate_code_id\",\"nameCh\":\"Rate code ID\",\"description\":null,\"obsLocation\":\"Rate code ID\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":6,\"tableModelId\":null,\"standRowId\":\"767881010837860352\",\"standRowName\":\"Rate code ID\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492388\",\"nameEn\":\"store_fwd_flag\",\"nameCh\":\"Storage forwarding flag\",\"description\":null,\"obsLocation\":\"Storage forwarding flag\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":7,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492423\",\"nameEn\":\"pu_location_id\",\"nameCh\":\"Pickup location\",\"description\":null,\"obsLocation\":\"Pickup location\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":8,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686621\",\"nameEn\":\"do_location_id\",\"nameCh\":\"Drop-off location\",\"description\":null,\"obsLocation\":\"Drop-off location\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":9,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686656\",\"nameEn\":\"payment_type\",\"nameCh\":\"Payment type\",\"description\":null,\"obsLocation\":\"Payment type\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":10,\"tableModelId\":null,\"standRowId\":\"767881011072741376\",\"standRowName\":\"Payment method\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686691\",\"nameEn\":\"fare_amount\",\"nameCh\":\"Fare amount\",\"description\":null,\"obsLocation\":\"Fare amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":11,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686726\",\"nameEn\":\"extra\",\"nameCh\":\"Extra fee\",\"description\":null,\"obsLocation\":\"Extra fee\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":12,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880926\",\"nameEn\":\"mta_tax\",\"nameCh\":\"MTA tax\",\"description\":null,\"obsLocation\":\"MTA tax\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":13,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880961\",\"nameEn\":\"tip_amount\",\"nameCh\":\"Tip amount\",\"description\":null,\"obsLocation\":\"Tip amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":14,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880996\",\"nameEn\":\"tolls_amount\",\"nameCh\":\"Toll\",\"description\":null,\"obsLocation\":\"Toll\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":15,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148881031\",\"nameEn\":\"improvement_surcharge\",\"nameCh\":\"Improvement surcharge\",\"description\":null,\"obsLocation\":\"Improvement surcharge\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":16,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541153075209\",\"nameEn\":\"total_amount\",\"nameCh\":\"Total amount\",\"description\":null,\"obsLocation\":\"Total amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":17,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null}],\"relations\":[],\"reverseRelations\":[],\"mappings\":null,\"isPartition\":false,\"partition\":false,\"nameEn\":\"dwi_taxi_trip_data\",\"nameCh\":\"Standard trip data\",\"tagList\":[],\"lastL2Id\":\"767858832750817280\"}",
                  "biz_info_obj": null,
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
                "attributes": [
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
                "code_table": {
                  "code_table_fields": [
                    {
                      "code_table_field_values": [],
                      "data_type": "STRING",
                      "description": "",
                      "name_ch": "Message",
                      "name_en": "code",
                      "ordinal": 1
                    },
                    {
                      "code_table_field_values": [],
                      "data_type": "STRING",
                      "description": "",
                      "name_ch": "Value",
                      "name_en": "value",
                      "ordinal": 2
                    }
                  ],
                  "description": "",
                  "directory_id": "793889572823142400",
                  "name_ch": "demo",
                  "name_en": "demo",
                  "tb_version": 0
                },
                "code_table_id": "string",
                "configs": "string",
                "create_by": "string",
                "create_time": "string",
                "datasource": {
                  "biz_id": "string",
                  "biz_type": "TABLE_MODE",
                  "db_name": "string",
                  "dw_id": "string",
                  "dw_name": "string",
                  "dw_type": "MRS_HIVE",
                  "id": "string",
                  "queue_name": "string",
                  "schema": "string"
                },
                "description": "string",
                "dev_version": "string",
                "dev_version_name": "string",
                "dimension_type": "COMMON",
                "distribute": "HASH",
                "distribute_column": "string",
                "env_type": "INVALID_TYPE",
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
                          "string"
                        ],
                        "detail_attr_name_chs": [
                          "string"
                        ],
                        "detail_attr_name_ens": [
                          "string"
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
                "id": "string",
                "l1": "Urban traffic",
                "l1_id": "string",
                "l2": "Trip Record",
                "l2_id": "873232716601204736",
                "l3": "stand_stroke",
                "l3_id": "string",
                "mappings": [
                  {
                    "create_by": "string",
                    "create_time": "string",
                    "description": "string",
                    "details": [
                      {
                        "create_by": "string",
                        "create_time": "string",
                        "id": "string",
                        "mapping_id": "string",
                        "remark": "string",
                        "src_attr_id_list": [
                          "string"
                        ],
                        "src_attr_ids": "string",
                        "src_attr_names": [
                          "string"
                        ],
                        "src_table_db_names": [
                          "string"
                        ],
                        "src_table_id_list": [
                          "string"
                        ],
                        "src_table_ids": "string",
                        "src_table_model_ids": [
                          "string"
                        ],
                        "src_table_names": [
                          "string"
                        ],
                        "target_attr": {},
                        "target_attr_id": "string",
                        "target_attr_name": "string",
                        "update_by": "string",
                        "update_time": "string"
                      }
                    ],
                    "id": "string",
                    "name": "string",
                    "source_fields": [
                      {
                        "changed": true,
                        "field_ids": "string",
                        "field_names": [
                          "string"
                        ],
                        "target_field_id": "string",
                        "target_field_name": "string",
                        "transform_expression": "string"
                      }
                    ],
                    "source_tables": [
                      {
                        "join_fields": [
                          {
                            "field1_id": "string",
                            "field1_name": "string",
                            "field2_id": "string",
                            "field2_name": "string"
                          }
                        ],
                        "join_type": "LEFT",
                        "table1_id": "string",
                        "table1_name": "string",
                        "table2_id": "string",
                        "table2_name": "string"
                      }
                    ],
                    "src_model_id": "string",
                    "src_model_name": "string",
                    "target_table_id": "string",
                    "target_table_name": "string",
                    "update_by": "string",
                    "update_time": "string",
                    "view_text": "string"
                  }
                ],
                "model": {
                  "biz_catalog_ids": null,
                  "create_by": "ei_dgc",
                  "create_time": "2022-03-16T15:06:59.333+08:00",
                  "databases": null,
                  "description": "this is an example.",
                  "dw_type": "UNSPECIFIED",
                  "frequent": false,
                  "id": "953670725619867648",
                  "is_physical": false,
                  "level": null,
                  "name": "test",
                  "top": true,
                  "type": "THIRD_NF",
                  "update_by": "ei_dgc",
                  "update_time": "2022-03-16T15:06:59.333+08:00"
                },
                "model_id": "string",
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
                "obs_location": "string",
                "owner": "string",
                "prod_version": "string",
                "prod_version_name": "string",
                "self_defined_fields": [
                  {
                    "fd_name_ch": "string",
                    "fd_name_en": "string",
                    "fd_value": "string",
                    "not_null": true
                  }
                ],
                "status": "PUBLISHED",
                "table_type": "string",
                "update_by": "string",
                "update_time": "string"
              },
              "dimension_attr_id": "string",
              "dimension_id": "string",
              "domain_type": "NUMBER",
              "fact_logic_table_id": "string",
              "id": "string",
              "is_foreign_key": true,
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
              "role": "string",
              "secrecy_levels": [
                {
                  "biz_id": "string",
                  "biz_type": "TABLE_MODE",
                  "create_by": "string",
                  "create_time": "string",
                  "description": "string",
                  "id": "string",
                  "secrecyLevel_id": "string",
                  "secrecyLevel_name": "string",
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
              "stand_row_name": "string"
            }
          ],
          "meta_data_link": "CREATE_SUCCESS",
          "model": {
            "biz_catalog_ids": null,
            "create_by": "ei_dgc",
            "create_time": "2022-03-16T15:06:59.333+08:00",
            "databases": null,
            "description": "this is an example.",
            "dw_type": "UNSPECIFIED",
            "frequent": false,
            "id": "953670725619867648",
            "is_physical": false,
            "level": null,
            "name": "test",
            "top": true,
            "type": "THIRD_NF",
            "update_by": "ei_dgc",
            "update_time": "2022-03-16T15:06:59.333+08:00"
          },
          "model_id": "string",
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
          "obs_location": "string",
          "owner": "string",
          "partition_conf": "string",
          "physical_table": "CREATE_SUCCESS",
          "prod_version": "string",
          "prod_version_name": "string",
          "quality_id": "string",
          "queue_name": "string",
          "reversed": true,
          "schema": "string",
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
          "status": "PUBLISHED",
          "summary_status": "CREATE_SUCCESS",
          "table_attributes": [
            {
              "alias": "string",
              "attribute_type": "TABLE_MODE",
              "data_type": "string",
              "data_type_extend": "string",
              "description": "string",
              "dimension": {
                "alias": "string",
                "approval_info": {
                  "approval_status": "DEVELOPING",
                  "approval_time": "2021-08-09T10:45:53+08:00",
                  "approval_type": "PUBLISH",
                  "approver": "user_abc",
                  "biz_id": "767881541136298009",
                  "biz_info": "{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1622188710000,\"l3Id\":\"767858832775983104\",\"l2Id\":\"767858832750817280\",\"alias\":null,\"extendInfo\":\"{\\\"columnTag\\\":\\\" \\\",\\\"tableTag\\\":\\\" \\\",\\\"dirtyOutDatabase\\\":\\\"\\\",\\\"dirtyOutPrefix\\\":\\\"\\\",\\\"dirtyOutSuffix\\\":\\\"\\\",\\\"dirtyOutSwitch\\\":\\\"false\\\"}\",\"id\":\"767881541136298009\",\"description\":\"bnvdxcf\",\"tenantId\":\"62099355b894428e8916573ae635f1f9-workspace-81925a12ee4641f695d2f8d0112b33a4\",\"tbName\":\"dwi_taxi_trip_data\",\"tbLogicName\":\"Standard trip data\",\"owner\":\"CLOUDBU_TIXA_DATA\",\"queueName\":\"default\",\"schema\":\"\",\"dbName\":\"autotest\",\"distribute\":null,\"distributeColumn\":null,\"dwId\":\"8a94804c753782fb017540fdd3d1001a\",\"dwName\":\"dws\",\"dwType\":\"DWS\",\"physicalTable\":\"CREATE_SUCCESS\",\"technicalAsset\":\"UPDATE_SUCCESS\",\"businessAsset\":\"UPDATE_SUCCESS\",\"metaDataLink\":\"UPDATE_SUCCESS\",\"dataQuality\":\"UPDATE_SUCCESS\",\"dlfTask\":\"NO_NEED\",\"summaryStatus\":\"SUMMARY_SUCCESS\",\"publishToDlm\":null,\"apiId\":null,\"tbLogicGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"tbGuid\":\"461539cc-9e0c-43e0-ae03-947f2b325d4a\",\"tbId\":\"NativeTable-8a94804c753782fb017540fdd3d1001a-autotest-dwi_taxi_trip_data\",\"partitionConf\":\"\",\"qualityOwner\":null,\"qualityId\":\"791335443617796097\",\"useRecentlyPartition\":false,\"reversed\":null,\"dirtyOutSwitch\":false,\"dirtyOutDatabase\":\"\",\"dirtyOutPrefix\":\"\",\"dirtyOutSuffix\":\"\",\"dlfTaskId\":null,\"selfDefinedFields\":null,\"scheduleTime\":null,\"modelId\":\"767857927888449536\",\"parentTableId\":null,\"parentTableName\":null,\"parentTableCode\":null,\"logicTbName\":\"Standard trip data\",\"logicTbGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"logicTbId\":null,\"bizCatalogId\":\"767858832775983104\",\"bizCatalogGuid\":null,\"catalogPath\":\"{\\\"l1Id\\\":\\\"767858832738234368\\\",\\\"l2Id\\\":\\\"767858832750817280\\\",\\\"l3Id\\\":\\\"767858832775983104\\\",\\\"l4Id\\\":\\\"\\\",\\\"l5Id\\\":\\\"\\\",\\\"l6Id\\\":\\\"\\\",\\\"l7Id\\\":\\\"\\\"}\",\"secretType\":\"PUBLIC\",\"tableType\":\"MANAGED\",\"dataFormat\":\"Parquet\",\"configs\":\"{}\",\"obsBucket\":null,\"obsLocation\":null,\"approval\":null,\"tags\":[],\"attributes\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136297993\",\"nameEn\":\"vendor_id\",\"nameCh\":\"Vendor ID\",\"description\":null,\"obsLocation\":\"Vendor ID\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":1,\"tableModelId\":null,\"standRowId\":\"767881011295039488\",\"standRowName\":\"Vendor\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298028\",\"nameEn\":\"tpep_pickup_datetime\",\"nameCh\":\"Pickup time\",\"description\":null,\"obsLocation\":\"Pickup time\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":2,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298063\",\"nameEn\":\"tpep_dropoff_datetime\",\"nameCh\":\"Drop-off time\",\"description\":null,\"obsLocation\":\"Drop-off time\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":3,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298098\",\"nameEn\":\"passenger_count\",\"nameCh\":\"Number of passengers\",\"description\":null,\"obsLocation\":\"Number of passengers\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":4,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"ei_dlf_l00341563\",\"updateBy\":\"ei_dlf_l00341563\",\"createTime\":1622274591202,\"updateTime\":1622274591202,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"846326339438075904\",\"tableId\":\"767881541136298009\",\"attrId\":\"767881541136298098\",\"bizType\":\"TABLE_MODEL_ATTRIBUTE\",\"tenantId\":null,\"dataQualityId\":\"5\",\"dataQualityName\":\"Field with a null value\",\"alertConf\":\"${3}\u003e0.5\",\"resultDescription\":\"Number of rows with a null value : ${1}, Total number of rows : ${2}, Null value rate : ${3}\",\"extendInfo\":null,\"codeTableInfo\":null,\"expression\":null,\"fromStandard\":null,\"showControl\":0,\"nameEn\":\"Field with a null value\",\"nameCh\":\"Field with a null value\",\"status\":null,\"lastL2Id\":null}],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492318\",\"nameEn\":\"trip_distance\",\"nameCh\":\"Trip distance\",\"description\":null,\"obsLocation\":\"Trip distance\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":5,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492353\",\"nameEn\":\"rate_code_id\",\"nameCh\":\"Rate code ID\",\"description\":null,\"obsLocation\":\"Rate code ID\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":6,\"tableModelId\":null,\"standRowId\":\"767881010837860352\",\"standRowName\":\"Rate code ID\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492388\",\"nameEn\":\"store_fwd_flag\",\"nameCh\":\"Storage forwarding flag\",\"description\":null,\"obsLocation\":\"Storage forwarding flag\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":7,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492423\",\"nameEn\":\"pu_location_id\",\"nameCh\":\"Pickup location\",\"description\":null,\"obsLocation\":\"Pickup location\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":8,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686621\",\"nameEn\":\"do_location_id\",\"nameCh\":\"Drop-off location\",\"description\":null,\"obsLocation\":\"Drop-off location\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":9,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686656\",\"nameEn\":\"payment_type\",\"nameCh\":\"Payment type\",\"description\":null,\"obsLocation\":\"Payment type\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":10,\"tableModelId\":null,\"standRowId\":\"767881011072741376\",\"standRowName\":\"Payment method\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686691\",\"nameEn\":\"fare_amount\",\"nameCh\":\"Fare amount\",\"description\":null,\"obsLocation\":\"Fare amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":11,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686726\",\"nameEn\":\"extra\",\"nameCh\":\"Extra fee\",\"description\":null,\"obsLocation\":\"Extra fee\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":12,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880926\",\"nameEn\":\"mta_tax\",\"nameCh\":\"MTA tax\",\"description\":null,\"obsLocation\":\"MTA tax\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":13,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880961\",\"nameEn\":\"tip_amount\",\"nameCh\":\"Tip amount\",\"description\":null,\"obsLocation\":\"Tip amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":14,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880996\",\"nameEn\":\"tolls_amount\",\"nameCh\":\"Toll\",\"description\":null,\"obsLocation\":\"Toll\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":15,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148881031\",\"nameEn\":\"improvement_surcharge\",\"nameCh\":\"Improvement surcharge\",\"description\":null,\"obsLocation\":\"Improvement surcharge\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":16,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541153075209\",\"nameEn\":\"total_amount\",\"nameCh\":\"Total amount\",\"description\":null,\"obsLocation\":\"Total amount\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":17,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null}],\"relations\":[],\"reverseRelations\":[],\"mappings\":null,\"isPartition\":false,\"partition\":false,\"nameEn\":\"dwi_taxi_trip_data\",\"nameCh\":\"Standard trip data\",\"tagList\":[],\"lastL2Id\":\"767858832750817280\"}",
                  "biz_info_obj": null,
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
                "attributes": [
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
                "code_table": {
                  "code_table_fields": [
                    {
                      "code_table_field_values": [],
                      "data_type": "STRING",
                      "description": "",
                      "name_ch": "Message",
                      "name_en": "code",
                      "ordinal": 1
                    },
                    {
                      "code_table_field_values": [],
                      "data_type": "STRING",
                      "description": "",
                      "name_ch": "Value",
                      "name_en": "value",
                      "ordinal": 2
                    }
                  ],
                  "description": "",
                  "directory_id": "793889572823142400",
                  "name_ch": "demo",
                  "name_en": "demo",
                  "tb_version": 0
                },
                "code_table_id": "string",
                "configs": "string",
                "create_by": "string",
                "create_time": "string",
                "datasource": {
                  "biz_id": "string",
                  "biz_type": "TABLE_MODE",
                  "db_name": "string",
                  "dw_id": "string",
                  "dw_name": "string",
                  "dw_type": "MRS_HIVE",
                  "id": "string",
                  "queue_name": "string",
                  "schema": "string"
                },
                "description": "string",
                "dev_version": "string",
                "dev_version_name": "string",
                "dimension_type": "COMMON",
                "distribute": "HASH",
                "distribute_column": "string",
                "env_type": "INVALID_TYPE",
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
                          "string"
                        ],
                        "detail_attr_name_chs": [
                          "string"
                        ],
                        "detail_attr_name_ens": [
                          "string"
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
                "id": "string",
                "l1": "Urban traffic",
                "l1_id": "string",
                "l2": "Trip Record",
                "l2_id": "873232716601204736",
                "l3": "stand_stroke",
                "l3_id": "string",
                "mappings": [
                  {
                    "create_by": "string",
                    "create_time": "string",
                    "description": "string",
                    "details": [
                      {
                        "create_by": "string",
                        "create_time": "string",
                        "id": "string",
                        "mapping_id": "string",
                        "remark": "string",
                        "src_attr_id_list": [
                          "string"
                        ],
                        "src_attr_ids": "string",
                        "src_attr_names": [
                          "string"
                        ],
                        "src_table_db_names": [
                          "string"
                        ],
                        "src_table_id_list": [
                          "string"
                        ],
                        "src_table_ids": "string",
                        "src_table_model_ids": [
                          "string"
                        ],
                        "src_table_names": [
                          "string"
                        ],
                        "target_attr": {},
                        "target_attr_id": "string",
                        "target_attr_name": "string",
                        "update_by": "string",
                        "update_time": "string"
                      }
                    ],
                    "id": "string",
                    "name": "string",
                    "source_fields": [
                      {
                        "changed": true,
                        "field_ids": "string",
                        "field_names": [
                          "string"
                        ],
                        "target_field_id": "string",
                        "target_field_name": "string",
                        "transform_expression": "string"
                      }
                    ],
                    "source_tables": [
                      {
                        "join_fields": [
                          {
                            "field1_id": "string",
                            "field1_name": "string",
                            "field2_id": "string",
                            "field2_name": "string"
                          }
                        ],
                        "join_type": "LEFT",
                        "table1_id": "string",
                        "table1_name": "string",
                        "table2_id": "string",
                        "table2_name": "string"
                      }
                    ],
                    "src_model_id": "string",
                    "src_model_name": "string",
                    "target_table_id": "string",
                    "target_table_name": "string",
                    "update_by": "string",
                    "update_time": "string",
                    "view_text": "string"
                  }
                ],
                "model": {
                  "biz_catalog_ids": null,
                  "create_by": "ei_dgc",
                  "create_time": "2022-03-16T15:06:59.333+08:00",
                  "databases": null,
                  "description": "this is an example.",
                  "dw_type": "UNSPECIFIED",
                  "frequent": false,
                  "id": "953670725619867648",
                  "is_physical": false,
                  "level": null,
                  "name": "test",
                  "top": true,
                  "type": "THIRD_NF",
                  "update_by": "ei_dgc",
                  "update_time": "2022-03-16T15:06:59.333+08:00"
                },
                "model_id": "string",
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
                "obs_location": "string",
                "owner": "string",
                "prod_version": "string",
                "prod_version_name": "string",
                "self_defined_fields": [
                  {
                    "fd_name_ch": "string",
                    "fd_name_en": "string",
                    "fd_value": "string",
                    "not_null": true
                  }
                ],
                "status": "PUBLISHED",
                "table_type": "string",
                "update_by": "string",
                "update_time": "string"
              },
              "dimension_attr_id": "string",
              "dimension_id": "string",
              "domain_type": "NUMBER",
              "fact_logic_table_id": "string",
              "id": "string",
              "is_foreign_key": true,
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
              "role": "string",
              "secrecy_levels": [
                {
                  "biz_id": "string",
                  "biz_type": "TABLE_MODE",
                  "create_by": "string",
                  "create_time": "string",
                  "description": "string",
                  "id": "string",
                  "secrecyLevel_id": "string",
                  "secrecyLevel_name": "string",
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
              "stand_row_name": "string"
            }
          ],
          "table_type": "string",
          "tb_guid": "a268644b-31b6-42e5-84ec-e35c31b541a5",
          "tb_id": "string",
          "tb_logic_guid": "8948f715-3567-4684-9950-e3ed01e77121",
          "tb_logic_name": "string",
          "tb_name": "string",
          "technical_asset": "CREATE_SUCCESS",
          "update_time": "string"
        }
      ],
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
