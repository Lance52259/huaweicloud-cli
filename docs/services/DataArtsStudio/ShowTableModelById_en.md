# ShowTableModelById

This API is used to obtain model table details by ID.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/design/table-model/{{id}}`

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
  --latest
    optional    boolean    query    Indicates whether to query the latest.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowTableModelById --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowTableModelById --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "id": "value",
    "project_id": "value"
  },
  "query": {
    "latest": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowTableModelById --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.id
    string    ID, which is a string
  data.value.model_id
    string    ID of the relational model, which is a string
  data.value.parent_table_id
    string    Parent table ID, which is a string
  data.value.parent_table_name
    string    Parent table name, which is read-only.
  data.value.parent_table_code
    string    Parent table code, which is read-only.
  data.value.related_logic_table_id
    string    ID of the associated logical entity, which is a string
  data.value.related_logic_table_name
    string    Name of an associated logical entity.
  data.value.related_logic_table_model_id
    string    ID of the model associated with a logical entity, which is a string
  data.value.related_logic_table_model_name
    string    Name of the model associated with a logical entity.
  data.value.model.id
    string    ID, which is a string
  data.value.model.name
    string    Name of the workspace.
  data.value.model.description
    string    Description.
  data.value.model.is_physical
    boolean    Indicates whether a table is a physical table.
  data.value.model.frequent
    boolean    Indicates whether it is commonly used.
  data.value.model.top
    boolean    Hierarchical governance.
  data.value.model.level
    string    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  data.value.model.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.model.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.model.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.model.create_by
    string    Creator.
  data.value.model.update_by
    string    Person who updates the information.
  data.value.model.type
    string    Defines the workspace type enumeration.
    Options:
    - THIRD_NF: relational modeling
    - DIMENSION: dimensional modeling
  data.value.model.biz_catalog_ids
    string    {"l1Ids":[],"l2Ids":[],"l3Ids":[]}: ID list of associated service catalogs.
  data.value.model.databases.[N]
    array<string>    Array of database names.
  data.value.model.table_model_prefix
    string    Model verification prefix. The value contains a maximum of 100 characters, including digits, letters, and underscores (_), and starts with a letter.
  data.value.data_format
    string    Data Format,
  data.value.obs_bucket
    string    OBS bucket.
  data.value.obs_location
    string    Foreign Table Path
  data.value.configs
    string    Other configurations.
  data.value.table_type
    string    Table type, which is read-only.
  data.value.owner
    string    Person in charge.
  data.value.tb_name
    string    Table name.
  data.value.dw_id
    string    Data connection ID.
  data.value.db_name
    string    Indicates the database name.
  data.value.queue_name
    string    Queue required for executing SQL statements through the DLI data connection. This parameter is mandatory when the data connection type is DLI.
  data.value.schema
    string    Required by the DWS type.
  data.value.extend_info
    string    Indicates the extension information.
  data.value.tb_guid
    string    GUID after table materialization. This parameter is read-only.
  data.value.tb_id
    string    Data table ID. This parameter is read-only.
  data.value.logic_tb_name
    string    Name of a logical entity.
  data.value.logic_tb_guid
    string    GUID of a logical entity. This parameter is read-only.
  data.value.description
    string    Description.
  data.value.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.logic_tb_id
    string    ID of a logical entity, which is a string
  data.value.biz_catalog_id
    string    ID of the business catalog, which is a string
  data.value.catalog_path
    string    Path of the home service category: {"l1Id":"","l2Id":"","l3Id":""}.
  data.value.create_by
    string    Creator, which is read-only.
  data.value.update_by
    string    Updater, which is read-only.
  data.value.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.tags.[N].id
    string    ID, which is a string
  data.value.tags.[N].tag_id
    string    Tag ID, which is a string
  data.value.tags.[N].tag_name
    string    Tag name.
  data.value.tags.[N].biz_id
    string    Entity ID, which is a string
  data.value.tags.[N].biz_type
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
  data.value.tags.[N].create_by
    string    Creator.
  data.value.tags.[N].update_by
    string    Person who updates the information.
  data.value.tags.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.tags.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.approval_info.id
    string    Application ID, which is a string
  data.value.approval_info.tenant_id
    string    Project ID. For details about how to obtain the project ID, see the API path parameter project_id.
  data.value.approval_info.name_ch
    string    Chinese name of a service.
  data.value.approval_info.name_en
    string    English name of a service.
  data.value.approval_info.biz_id
    string    Business ID, which is a string
  data.value.approval_info.biz_type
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
  data.value.approval_info.biz_info
    string    Serialized service details. The type is string.
  data.value.approval_info.biz_info_obj
    object    Service details. The type is object.
  data.value.approval_info.biz_version
    integer    Service version.
  data.value.approval_info.biz_status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.approval_info.approval_status
    string    Service approval status. This parameter is read-only.
    Options:
    - DEVELOPING: being reviewed
    - APPROVED: approved
    - REJECT: rejected
    - WITHDREW: approval cancellation
  data.value.approval_info.approval_type
    string    Service review type.
    Options:
    - PUBLISH: released
    - OFFLINE: offline
  data.value.approval_info.submit_time
    string    Submitted At
  data.value.approval_info.create_by
    string    Creator.
  data.value.approval_info.l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.approval_info.l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.approval_info.l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.approval_info.approval_time
    string    Review time.
  data.value.approval_info.approver
    string    Reviewer.
  data.value.approval_info.email
    string    Email address of the reviewer.
  data.value.approval_info.msg
    string    Review information.
  data.value.approval_info.directory_path
    string    Directory tree.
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
  data.value.attributes.[N].id
    string    ID, which is a string
  data.value.attributes.[N].name_en
    string    Field name.
  data.value.attributes.[N].name_ch
    string    Service attribute.
  data.value.attributes.[N].description
    string    Description.
  data.value.attributes.[N].obs_location
    string    OBS path, which is a subpath.
  data.value.attributes.[N].create_by
    string    Creator.
  data.value.attributes.[N].update_by
    string    Person who updates the information.
  data.value.attributes.[N].data_type
    string    Field type
  data.value.attributes.[N].domain_type
    string    Domain to which a field type belongs.
    Options:
    - NUMBER: number
    - STRING: character type
    - DATETIME: date type
    - BLOB: large object (BLOB)
    - OTHER: other types
  data.value.attributes.[N].data_type_extend
    string    Extended field of the data type.
  data.value.attributes.[N].is_primary_key
    boolean    Indicates whether a key is a primary key.
  data.value.attributes.[N].is_partition_key
    boolean    Indicates whether the key is a partition key.
  data.value.attributes.[N].is_foreign_key
    boolean    Indicates whether a key is a foreign key.
  data.value.attributes.[N].extend_field
    boolean    Indicates whether an attribute is inherited.
  data.value.attributes.[N].not_null
    boolean    Indicates whether the value is empty.
  data.value.attributes.[N].ordinal
    integer    Sequence number.
  data.value.attributes.[N].table_model_id
    string    ID of the relational model, which is a string
  data.value.attributes.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.attributes.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.attributes.[N].tags.[N].id
    string    ID, which is a string
  data.value.attributes.[N].tags.[N].name
    string    Label name
  data.value.attributes.[N].tags.[N].description
    string    Description.
  data.value.attributes.[N].tags.[N].create_by
    string    Creator.
  data.value.attributes.[N].tags.[N].update_by
    string    Person who updates the information.
  data.value.attributes.[N].tags.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.attributes.[N].tags.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.attributes.[N].tags.[N].new_biz.id
    string    Field ID, which is a string
  data.value.attributes.[N].tags.[N].new_biz.biz_type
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
  data.value.attributes.[N].tags.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.attributes.[N].tags.[N].new_biz.biz_info
    string    Business object information.
  data.value.attributes.[N].tags.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.attributes.[N].tags.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.attributes.[N].tags.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.attributes.[N].tags.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.attributes.[N].secrecy_levels.[N].id
    string    Security level ID, which is a string
  data.value.attributes.[N].secrecy_levels.[N].uuid
    string    Data security primary key.
  data.value.attributes.[N].secrecy_levels.[N].name
    string    Confidentiality name.
  data.value.attributes.[N].secrecy_levels.[N].slevel
    integer    Confidentiality level.
  data.value.attributes.[N].secrecy_levels.[N].description
    string    Confidentiality description.
  data.value.attributes.[N].secrecy_levels.[N].create_by
    string    Creator.
  data.value.attributes.[N].secrecy_levels.[N].update_by
    string    Person who updates the information.
  data.value.attributes.[N].secrecy_levels.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.attributes.[N].secrecy_levels.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.attributes.[N].secrecy_levels.[N].new_biz.id
    string    Field ID, which is a string
  data.value.attributes.[N].secrecy_levels.[N].new_biz.biz_type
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
  data.value.attributes.[N].secrecy_levels.[N].new_biz.biz_id
    string    Business ID, which is a string
  data.value.attributes.[N].secrecy_levels.[N].new_biz.biz_info
    string    Business object information.
  data.value.attributes.[N].secrecy_levels.[N].new_biz.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.attributes.[N].secrecy_levels.[N].new_biz.biz_version
    integer    Service version, which is read-only.
  data.value.attributes.[N].secrecy_levels.[N].new_biz.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.attributes.[N].secrecy_levels.[N].new_biz.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.attributes.[N].stand_row_id
    string    ID of the associated data standard, which is a string
  data.value.attributes.[N].stand_row_name
    string    Name of the associated data standard. This parameter is read-only.
  data.value.attributes.[N].quality_infos.[N].id
    string    ID, which is a string
  data.value.attributes.[N].quality_infos.[N].table_id
    string    Table ID, which is a read-only string
  data.value.attributes.[N].quality_infos.[N].attr_id
    string    Attribute ID, which is a read-only string
  data.value.attributes.[N].quality_infos.[N].biz_type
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
  data.value.attributes.[N].quality_infos.[N].data_quality_id
    string    Quality ID, which is a string
  data.value.attributes.[N].quality_infos.[N].show_control
    integer    Indicates whether to display the regular expression.
  data.value.attributes.[N].quality_infos.[N].data_quality_name
    string    Quality name.
  data.value.attributes.[N].quality_infos.[N].alert_conf
    string    Configure alarms.
  data.value.attributes.[N].quality_infos.[N].expression
    string    Regular expression configuration in regular expression-related validation rules.
  data.value.attributes.[N].quality_infos.[N].extend_info
    string    Indicates the extension information.
  data.value.attributes.[N].quality_infos.[N].from_standard
    boolean    Indicates whether the data comes from the data standard quality configuration. This parameter is read-only.
  data.value.attributes.[N].quality_infos.[N].result_description
    string    Result description.
  data.value.attributes.[N].quality_infos.[N].create_by
    string    Creator, which is read-only.
  data.value.attributes.[N].quality_infos.[N].update_by
    string    Updater, which is read-only.
  data.value.attributes.[N].quality_infos.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.attributes.[N].quality_infos.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.attributes.[N].alias
    string    Alias
  data.value.attributes.[N].self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.attributes.[N].self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.attributes.[N].self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.attributes.[N].self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.attributes.[N].code
    string    Logical Attribute Code
  data.value.attributes.[N].related_logic_attr_id
    string    ID of the associated logical attribute, which is a string
  data.value.attributes.[N].related_logic_attr_name
    string    Associated Logical Entity Attribute Name (Zh)
  data.value.attributes.[N].related_logic_attr_name_en
    string    Associated Logical Entity Attribute Name (En)
  data.value.mappings.[N].id
    string    ID, which is a string
  data.value.mappings.[N].name
    string    Name.
  data.value.mappings.[N].description
    string    Description.
  data.value.mappings.[N].target_table_id
    string    Destination table ID, which is a string
  data.value.mappings.[N].src_model_id
    string    ID of the relational model for the source table. The value is a string.
  data.value.mappings.[N].src_model_name
    string    Source model name.
  data.value.mappings.[N].view_text
    string    Source of the collected view. The dws view is used reversely.
  data.value.mappings.[N].target_table_name
    string    Name of the destination table.
  data.value.mappings.[N].details.[N].id
    string    ID, which is a string
  data.value.mappings.[N].details.[N].mapping_id
    string    Name.
  data.value.mappings.[N].details.[N].target_attr_id
    string    ID of the destination attribute, which is a string
  data.value.mappings.[N].details.[N].target_attr_name
    string    Sort by destination field.
  data.value.mappings.[N].details.[N].src_table_ids
    string    Source table ID.
  data.value.mappings.[N].details.[N].src_table_names.[N]
    array<string>    Source table name array, which is read-only.
  data.value.mappings.[N].details.[N].src_table_db_names.[N]
    array<string>    Database name array of the source table. This parameter is read-only.
  data.value.mappings.[N].details.[N].src_table_model_ids.[N]
    array<string>    IDs of the relational models for the source tables. The value is a read-only string.
  data.value.mappings.[N].details.[N].src_table_id_list.[N]
    array<string>    IDs of source tables. The value is a read-only string.
  data.value.mappings.[N].details.[N].src_attr_ids
    string    ID of a field in the source table.
  data.value.mappings.[N].details.[N].src_attr_names.[N]
    array<string>    Array of field names in the source table. This parameter is read-only.
  data.value.mappings.[N].details.[N].src_attr_id_list.[N]
    array<string>    IDs of the source table attributes. The value is a read-only string.
  data.value.mappings.[N].details.[N].remark
    string    Description.
  data.value.mappings.[N].details.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.mappings.[N].details.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.mappings.[N].details.[N].create_by
    string    Creator.
  data.value.mappings.[N].details.[N].update_by
    string    Person who updates the information.
  data.value.mappings.[N].details.[N].target_attr
    object    Target attribute.
  data.value.mappings.[N].source_tables.[N].table1_id
    string    Table 1 ID, which is a string
  data.value.mappings.[N].source_tables.[N].table2_id
    string    Table 2 ID, which is a string
  data.value.mappings.[N].source_tables.[N].table1_name
    string    Name of table 1.
  data.value.mappings.[N].source_tables.[N].table2_name
    string    Name of table 2.
  data.value.mappings.[N].source_tables.[N].join_type
    string    Association type.
    Options:
    - LEFT: left outer join
    - RIGHT: right outer join
    - INNER: inner join
    - FULL: full connection
  data.value.mappings.[N].source_tables.[N].join_fields.[N].field1_id
    string    Attribute 1 ID, which is a string
  data.value.mappings.[N].source_tables.[N].join_fields.[N].field2_id
    string    Attribute 2 ID, which is a string
  data.value.mappings.[N].source_tables.[N].join_fields.[N].field1_name
    string    Name of attribute 1.
  data.value.mappings.[N].source_tables.[N].join_fields.[N].field2_name
    string    Name of attribute 2.
  data.value.mappings.[N].source_fields.[N].target_field_id
    string    ID of the target field, which is a field in the current table. The ID is a string.
  data.value.mappings.[N].source_fields.[N].target_field_name
    string    Target field code.
  data.value.mappings.[N].source_fields.[N].field_ids
    string    Source field ID. Use commas (,) to separate multiple IDs.
  data.value.mappings.[N].source_fields.[N].transform_expression
    string    Conversion expression.
  data.value.mappings.[N].source_fields.[N].field_names.[N]
    array<string>    List of source field names.
  data.value.mappings.[N].source_fields.[N].changed
    boolean    Indicates whether a field is changed.
  data.value.mappings.[N].create_time
    string    Creation time. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.mappings.[N].update_time
    string    Update time. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.mappings.[N].create_by
    string    Creator.
  data.value.mappings.[N].update_by
    string    Person who updates the information.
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
  data.value.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.dw_name
    string    Data connection name. This parameter is read-only and does not need to be set when you create or update a data connection.
  data.value.l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.l1_id
    string    Subject area group ID, which is a read-only string
  data.value.l2_id
    string    Subject area ID. This parameter is read-only and does not need to be set during creation and update.
  data.value.l3_id
    string    Business object ID, which is a read-only string
  data.value.partition_conf
    string    Partition expression.
  data.value.dlf_task_id
    string    ID of a DLF job.
  data.value.use_recently_partition
    boolean    Indicates whether to use the latest partition.
  data.value.reversed
    boolean    Indicates whether it is reverse.
  data.value.dirty_out_switch
    boolean    Indicates whether to output abnormal data.
  data.value.dirty_out_database
    string    Abnormal data output library.
  data.value.dirty_out_prefix
    string    Prefix of an exception table.
  data.value.dirty_out_suffix
    string    Suffix of an exception table.
  data.value.quality_owner
    string    Quality owner.
  data.value.quality_id
    string    Quality ID, which is a string
  data.value.distribute
    string    DISTRIBUTE BY [HASH(column)|REPLICATION].
    Options:
    - HASH: Hashes specified columns and distributes data to specified DNs through mapping.
    - REPLICATION: Each row in the table exists on all DNs, that is, each DN has complete table data.
  data.value.distribute_column
    string    DISTRIBUTE BY HASH column.
  data.value.is_partition
    boolean    Indicates whether the table is a partition table. This parameter is read-only.
  data.value.physical_table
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
  data.value.dev_physical_table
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
  data.value.technical_asset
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
  data.value.business_asset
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
  data.value.meta_data_link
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
  data.value.data_quality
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
  data.value.summary_status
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
  data.value.dev_version
    string    Development environment version, which is a read-only string
  data.value.prod_version
    string    Production environment version, which is a read-only string
  data.value.dev_version_name
    string    Version name of the development environment, which is read-only
  data.value.prod_version_name
    string    Version name of the production environment, which is read-only
  data.value.env_type
    string    Type of the development and production environment.
    Options:
    - INVALID_TYPE: invalid environment
    - DEV_TYPE: development environment
    - PROD_TYPE: production environment
    - DEV_PROD_TYPE: development and production environment
  data.value.alias
    string    Alias
  data.value.self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.self_defined_fields.[N].fd_value
    string    Attribute value
  data.value.code
    string    Message
  data.value.has_related_physical_table
    boolean    Indicates whether an associated physical table exists.
  data.value.has_related_logic_table
    boolean    Indicates whether an associated logical entity exists.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": {
      "alias": null,
      "approval_info": {
        "approval_status": "APPROVED",
        "approval_time": "2022-08-25T10:55:41+08:00",
        "approval_type": null,
        "approver": "abc",
        "biz_id": "1012314146584301568",
        "biz_info": null,
        "biz_info_obj": null,
        "biz_status": "PUBLISHED",
        "biz_type": null,
        "biz_version": 0,
        "create_by": null,
        "directory_path": null,
        "email": null,
        "id": "1012314318533988352",
        "l1": null,
        "l2": null,
        "l3": null,
        "msg": "Fast Approval OK.",
        "name_ch": null,
        "name_en": null,
        "submit_time": "2022-08-25T10:55:41+08:00",
        "tenant_id": null
      },
      "attributes": [
        {
          "alias": "",
          "create_by": "abc",
          "create_time": "2022-08-25T10:55:00+08:00",
          "data_type": "STRING",
          "data_type_extend": "",
          "description": "",
          "domain_type": "STRING",
          "extend_field": false,
          "id": "1012314146626244608",
          "is_foreign_key": false,
          "is_partition_key": false,
          "is_primary_key": true,
          "name_ch": "Primary Key",
          "name_en": "id",
          "not_null": true,
          "obs_location": null,
          "ordinal": 1,
          "quality_infos": [
            {
              "data_quality_id": 3
            }
          ],
          "self_defined_fields": [],
          "stand_row_id": null,
          "stand_row_name": null,
          "table_model_id": null,
          "update_by": "abc",
          "update_time": "2022-08-25T10:55:00+08:00"
        },
        {
          "alias": "",
          "create_by": "abc",
          "create_time": "2022-08-25T10:55:00+08:00",
          "data_type": "STRING",
          "data_type_extend": "",
          "description": "",
          "domain_type": "STRING",
          "extend_field": false,
          "id": "1012314146626244609",
          "is_foreign_key": false,
          "is_partition_key": false,
          "is_primary_key": false,
          "name_ch": "Name",
          "name_en": "name",
          "not_null": false,
          "obs_location": null,
          "ordinal": 2,
          "quality_infos": [
            {
              "data_quality_id": 3
            }
          ],
          "self_defined_fields": [],
          "stand_row_id": null,
          "stand_row_name": null,
          "table_model_id": null,
          "update_by": "abc",
          "update_time": "2022-08-25T10:55:00+08:00"
        },
        {
          "alias": "",
          "create_by": "abc",
          "create_time": "2022-08-25T10:55:00+08:00",
          "data_type": "STRING",
          "data_type_extend": "",
          "description": "",
          "domain_type": "STRING",
          "extend_field": false,
          "id": "1012314146592690176",
          "is_foreign_key": false,
          "is_partition_key": false,
          "is_primary_key": false,
          "name_ch": "Age",
          "name_en": "age",
          "not_null": false,
          "obs_location": null,
          "ordinal": 3,
          "quality_infos": [
            {
              "data_quality_id": 3
            }
          ],
          "self_defined_fields": [],
          "stand_row_id": null,
          "stand_row_name": null,
          "table_model_id": null,
          "update_by": "abc",
          "update_time": "2022-08-25T10:55:00+08:00"
        }
      ],
      "biz_catalog_id": "1012306178602041344",
      "business_asset": "UPDATE_SUCCESS",
      "catalog_path": "Factory/Personnel management/Personnel archive",
      "configs": "{}",
      "create_by": "abc",
      "create_time": "2022-08-25T10:55:00+08:00",
      "data_format": "Parquet",
      "data_quality": "CREATE_SUCCESS",
      "db_name": "ctz_test",
      "description": "N/A",
      "dirty_out_database": "",
      "dirty_out_prefix": "",
      "dirty_out_suffix": "",
      "dirty_out_switch": false,
      "distribute": null,
      "distribute_column": null,
      "dlf_task_id": null,
      "dw_id": "2c9080f07b03db8d017b198a4a20002f",
      "dw_name": null,
      "dw_type": "DWS",
      "extend_info": "{\"dirtyOutDatabase\":\"\",\"dirtyOutPrefix\":\"\",\"dirtyOutSuffix\":\"\",\"dirtyOutSwitch\":\"false\"}",
      "id": "1012314146584301568",
      "is_partition": false,
      "l1": "Factory",
      "l1_id": "1012305751919689728",
      "l2": "Staff Management",
      "l2_id": "1012306048792526848",
      "l3": "Personnel Profile",
      "l3_id": "1012306178602041344",
      "logic_tb_guid": "1ab1a58b-9412-4901-bb80-4ccaaa0580e4",
      "logic_tb_id": null,
      "logic_tb_name": "staff_info",
      "mappings": [
        {
          "name": "test_mapping"
        }
      ],
      "meta_data_link": "UPDATE_FAILED",
      "model": {
        "name": "test",
        "type": "THIRD_NF"
      },
      "model_id": "873242752312385536",
      "new_biz": null,
      "obs_bucket": null,
      "obs_location": null,
      "owner": "",
      "parent_table_code": null,
      "parent_table_id": null,
      "parent_table_name": null,
      "partition_conf": null,
      "physical_table": "CREATE_SUCCESS",
      "quality_id": "1012314332484304897",
      "quality_owner": null,
      "queue_name": "default",
      "relations": [
        {
          "name": "test_relation"
        }
      ],
      "reversed": null,
      "schema": "",
      "self_defined_fields": null,
      "status": "PUBLISHED",
      "summary_status": "SUMMARY_FAILED",
      "table_type": "MANAGED",
      "tb_guid": null,
      "tb_id": "NativeTable-2c9080f07b03db8d017b198a4a20002f-ctz_test-staff_info",
      "tb_name": "staff_info",
      "technical_asset": "CREATE_FAILED",
      "update_by": "abc",
      "update_time": "2022-08-25T10:55:45+08:00",
      "use_recently_partition": false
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
