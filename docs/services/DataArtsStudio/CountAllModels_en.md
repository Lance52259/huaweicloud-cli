# CountAllModels

Outer-layer statistics on the relational modeling page.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/design/models/statistic`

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
```

## Examples

```bash
hcloud DataArtsStudio CountAllModels --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.value.frequent.[N].biz_type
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
  data.value.frequent.[N].level
    string    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  data.value.frequent.[N].db
    integer    Indicates the database.
  data.value.frequent.[N].tb
    integer    Data table.
  data.value.frequent.[N].tb_published
    integer    Released data table.
  data.value.frequent.[N].fd
    integer    Field.
  data.value.frequent.[N].fd_published
    integer    Published field.
  data.value.frequent.[N].st
    number    Standard coverage.
  data.value.frequent.[N].st_published
    number    Coverage of released standards.
  data.value.frequent.[N].model.id
    string    ID, which is a string
  data.value.frequent.[N].model.name
    string    Name of the workspace.
  data.value.frequent.[N].model.description
    string    Description.
  data.value.frequent.[N].model.is_physical
    boolean    Indicates whether a table is a physical table.
  data.value.frequent.[N].model.frequent
    boolean    Indicates whether it is commonly used.
  data.value.frequent.[N].model.top
    boolean    Hierarchical governance.
  data.value.frequent.[N].model.level
    string    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  data.value.frequent.[N].model.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.frequent.[N].model.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.frequent.[N].model.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.frequent.[N].model.create_by
    string    Creator.
  data.value.frequent.[N].model.update_by
    string    Person who updates the information.
  data.value.frequent.[N].model.type
    string    Defines the workspace type enumeration.
    Options:
    - THIRD_NF: relational modeling
    - DIMENSION: dimensional modeling
  data.value.frequent.[N].model.biz_catalog_ids
    string    {"l1Ids":[],"l2Ids":[],"l3Ids":[]}: ID list of associated service catalogs.
  data.value.frequent.[N].model.databases.[N]
    array<string>    Array of database names.
  data.value.frequent.[N].model.table_model_prefix
    string    Model verification prefix. The value contains a maximum of 100 characters, including digits, letters, and underscores (_), and starts with a letter.
  data.value.top.[N].biz_type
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
  data.value.top.[N].level
    string    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  data.value.top.[N].db
    integer    Indicates the database.
  data.value.top.[N].tb
    integer    Data table.
  data.value.top.[N].tb_published
    integer    Released data table.
  data.value.top.[N].fd
    integer    Field.
  data.value.top.[N].fd_published
    integer    Published field.
  data.value.top.[N].st
    number    Standard coverage.
  data.value.top.[N].st_published
    number    Coverage of released standards.
  data.value.top.[N].model.id
    string    ID, which is a string
  data.value.top.[N].model.name
    string    Name of the workspace.
  data.value.top.[N].model.description
    string    Description.
  data.value.top.[N].model.is_physical
    boolean    Indicates whether a table is a physical table.
  data.value.top.[N].model.frequent
    boolean    Indicates whether it is commonly used.
  data.value.top.[N].model.top
    boolean    Hierarchical governance.
  data.value.top.[N].model.level
    string    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  data.value.top.[N].model.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.top.[N].model.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.top.[N].model.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.top.[N].model.create_by
    string    Creator.
  data.value.top.[N].model.update_by
    string    Person who updates the information.
  data.value.top.[N].model.type
    string    Defines the workspace type enumeration.
    Options:
    - THIRD_NF: relational modeling
    - DIMENSION: dimensional modeling
  data.value.top.[N].model.biz_catalog_ids
    string    {"l1Ids":[],"l2Ids":[],"l3Ids":[]}: ID list of associated service catalogs.
  data.value.top.[N].model.databases.[N]
    array<string>    Array of database names.
  data.value.top.[N].model.table_model_prefix
    string    Model verification prefix. The value contains a maximum of 100 characters, including digits, letters, and underscores (_), and starts with a letter.
  data.value.logic.[N].biz_type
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
  data.value.logic.[N].level
    string    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  data.value.logic.[N].db
    integer    Indicates the database.
  data.value.logic.[N].tb
    integer    Data table.
  data.value.logic.[N].tb_published
    integer    Released data table.
  data.value.logic.[N].fd
    integer    Field.
  data.value.logic.[N].fd_published
    integer    Published field.
  data.value.logic.[N].st
    number    Standard coverage.
  data.value.logic.[N].st_published
    number    Coverage of released standards.
  data.value.logic.[N].model.id
    string    ID, which is a string
  data.value.logic.[N].model.name
    string    Name of the workspace.
  data.value.logic.[N].model.description
    string    Description.
  data.value.logic.[N].model.is_physical
    boolean    Indicates whether a table is a physical table.
  data.value.logic.[N].model.frequent
    boolean    Indicates whether it is commonly used.
  data.value.logic.[N].model.top
    boolean    Hierarchical governance.
  data.value.logic.[N].model.level
    string    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  data.value.logic.[N].model.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.logic.[N].model.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.logic.[N].model.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.logic.[N].model.create_by
    string    Creator.
  data.value.logic.[N].model.update_by
    string    Person who updates the information.
  data.value.logic.[N].model.type
    string    Defines the workspace type enumeration.
    Options:
    - THIRD_NF: relational modeling
    - DIMENSION: dimensional modeling
  data.value.logic.[N].model.biz_catalog_ids
    string    {"l1Ids":[],"l2Ids":[],"l3Ids":[]}: ID list of associated service catalogs.
  data.value.logic.[N].model.databases.[N]
    array<string>    Array of database names.
  data.value.logic.[N].model.table_model_prefix
    string    Model verification prefix. The value contains a maximum of 100 characters, including digits, letters, and underscores (_), and starts with a letter.
  data.value.physical.[N].biz_type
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
  data.value.physical.[N].level
    string    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  data.value.physical.[N].db
    integer    Indicates the database.
  data.value.physical.[N].tb
    integer    Data table.
  data.value.physical.[N].tb_published
    integer    Released data table.
  data.value.physical.[N].fd
    integer    Field.
  data.value.physical.[N].fd_published
    integer    Published field.
  data.value.physical.[N].st
    number    Standard coverage.
  data.value.physical.[N].st_published
    number    Coverage of released standards.
  data.value.physical.[N].model.id
    string    ID, which is a string
  data.value.physical.[N].model.name
    string    Name of the workspace.
  data.value.physical.[N].model.description
    string    Description.
  data.value.physical.[N].model.is_physical
    boolean    Indicates whether a table is a physical table.
  data.value.physical.[N].model.frequent
    boolean    Indicates whether it is commonly used.
  data.value.physical.[N].model.top
    boolean    Hierarchical governance.
  data.value.physical.[N].model.level
    string    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  data.value.physical.[N].model.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.physical.[N].model.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.physical.[N].model.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.physical.[N].model.create_by
    string    Creator.
  data.value.physical.[N].model.update_by
    string    Person who updates the information.
  data.value.physical.[N].model.type
    string    Defines the workspace type enumeration.
    Options:
    - THIRD_NF: relational modeling
    - DIMENSION: dimensional modeling
  data.value.physical.[N].model.biz_catalog_ids
    string    {"l1Ids":[],"l2Ids":[],"l3Ids":[]}: ID list of associated service catalogs.
  data.value.physical.[N].model.databases.[N]
    array<string>    Array of database names.
  data.value.physical.[N].model.table_model_prefix
    string    Model verification prefix. The value contains a maximum of 100 characters, including digits, letters, and underscores (_), and starts with a letter.
  data.value.dwr.biz_type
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
  data.value.dwr.level
    string    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  data.value.dwr.db
    integer    Indicates the database.
  data.value.dwr.tb
    integer    Data table.
  data.value.dwr.tb_published
    integer    Released data table.
  data.value.dwr.fd
    integer    Field.
  data.value.dwr.fd_published
    integer    Published field.
  data.value.dwr.st
    number    Standard coverage.
  data.value.dwr.st_published
    number    Coverage of released standards.
  data.value.dwr.model.id
    string    ID, which is a string
  data.value.dwr.model.name
    string    Name of the workspace.
  data.value.dwr.model.description
    string    Description.
  data.value.dwr.model.is_physical
    boolean    Indicates whether a table is a physical table.
  data.value.dwr.model.frequent
    boolean    Indicates whether it is commonly used.
  data.value.dwr.model.top
    boolean    Hierarchical governance.
  data.value.dwr.model.level
    string    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  data.value.dwr.model.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.dwr.model.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.dwr.model.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.dwr.model.create_by
    string    Creator.
  data.value.dwr.model.update_by
    string    Person who updates the information.
  data.value.dwr.model.type
    string    Defines the workspace type enumeration.
    Options:
    - THIRD_NF: relational modeling
    - DIMENSION: dimensional modeling
  data.value.dwr.model.biz_catalog_ids
    string    {"l1Ids":[],"l2Ids":[],"l3Ids":[]}: ID list of associated service catalogs.
  data.value.dwr.model.databases.[N]
    array<string>    Array of database names.
  data.value.dwr.model.table_model_prefix
    string    Model verification prefix. The value contains a maximum of 100 characters, including digits, letters, and underscores (_), and starts with a letter.
  data.value.dm.biz_type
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
  data.value.dm.level
    string    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  data.value.dm.db
    integer    Indicates the database.
  data.value.dm.tb
    integer    Data table.
  data.value.dm.tb_published
    integer    Released data table.
  data.value.dm.fd
    integer    Field.
  data.value.dm.fd_published
    integer    Published field.
  data.value.dm.st
    number    Standard coverage.
  data.value.dm.st_published
    number    Coverage of released standards.
  data.value.dm.model.id
    string    ID, which is a string
  data.value.dm.model.name
    string    Name of the workspace.
  data.value.dm.model.description
    string    Description.
  data.value.dm.model.is_physical
    boolean    Indicates whether a table is a physical table.
  data.value.dm.model.frequent
    boolean    Indicates whether it is commonly used.
  data.value.dm.model.top
    boolean    Hierarchical governance.
  data.value.dm.model.level
    string    Data governance layers.
    Options:
    - SDI: source data layer
    - DWI: data integration layer
    - DWR: data reporting layer
    - DM: data mart layer
  data.value.dm.model.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.dm.model.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.dm.model.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.dm.model.create_by
    string    Creator.
  data.value.dm.model.update_by
    string    Person who updates the information.
  data.value.dm.model.type
    string    Defines the workspace type enumeration.
    Options:
    - THIRD_NF: relational modeling
    - DIMENSION: dimensional modeling
  data.value.dm.model.biz_catalog_ids
    string    {"l1Ids":[],"l2Ids":[],"l3Ids":[]}: ID list of associated service catalogs.
  data.value.dm.model.databases.[N]
    array<string>    Array of database names.
  data.value.dm.model.table_model_prefix
    string    Model verification prefix. The value contains a maximum of 100 characters, including digits, letters, and underscores (_), and starts with a letter.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": {
      "dm": {
        "biz_type": "TABLE_MODE",
        "db": 0,
        "fd": 0,
        "fd_published": 0,
        "level": "SDI",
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
        "st": 0,
        "st_published": 0,
        "tb": 0,
        "tb_published": 0
      },
      "dwr": {
        "biz_type": "TABLE_MODE",
        "db": 0,
        "fd": 0,
        "fd_published": 0,
        "level": "SDI",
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
        "st": 0,
        "st_published": 0,
        "tb": 0,
        "tb_published": 0
      },
      "frequent": [
        {
          "biz_type": "TABLE_MODE",
          "db": 0,
          "fd": 0,
          "fd_published": 0,
          "level": "SDI",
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
          "st": 0,
          "st_published": 0,
          "tb": 0,
          "tb_published": 0
        }
      ],
      "logic": [
        {
          "biz_type": "TABLE_MODE",
          "db": 0,
          "fd": 0,
          "fd_published": 0,
          "level": "SDI",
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
          "st": 0,
          "st_published": 0,
          "tb": 0,
          "tb_published": 0
        }
      ],
      "physical": [
        {
          "biz_type": "TABLE_MODE",
          "db": 0,
          "fd": 0,
          "fd_published": 0,
          "level": "SDI",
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
          "st": 0,
          "st_published": 0,
          "tb": 0,
          "tb_published": 0
        }
      ],
      "top": [
        {
          "biz_type": "TABLE_MODE",
          "db": 0,
          "fd": 0,
          "fd_published": 0,
          "level": "SDI",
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
          "st": 0,
          "st_published": 0,
          "tb": 0,
          "tb_published": 0
        }
      ]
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
