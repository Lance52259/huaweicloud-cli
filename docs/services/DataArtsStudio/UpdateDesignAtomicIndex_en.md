# UpdateDesignAtomicIndex

This API is used to update a single atomic metric.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/design/atomic-indexs`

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
  --cal_exp
    required    string    body    Calculation expression, for example, 'sum(${fact_column_id})', where **fact_column_id** indicates the ID of the referenced field in the fact table
  --field_ids.[N]
    required    array<string>    body    Field ID, which is a string
  --l3_id
    required    string    body    Business object GUID, which is a string
  --name_ch
    required    string    body    Indicates the English name of an atomic metric.
  --name_en
    required    string    body    Indicates the English name of an atomic metric.
  --table_id
    required    string    body    Fact table ID, which is a string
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
  --biz_type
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
  --cal_fn_ids.[N]
    optional    array<string>    body    Reference function ID, which is a string
  --create_by
    optional    string    body    Creator.
  --create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --description
    optional    string    body    Description.
  --dw_type
    optional    string    body    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  --field_names.[N]
    optional    array<string>    body    Field name.
  --id
    optional    string    body    ID, which is a string
  --l1
    optional    string    body    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  --l1_id
    optional    string    body    Subject area group ID, which is a read-only string
  --l2
    optional    string    body    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  --l2_id
    optional    string    body    Subject area ID. This parameter is read-only and does not need to be set during creation and update.
  --l3
    optional    string    body    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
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
  --status
    optional    string    body    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  --tb_name
    optional    string    body    Name of a fact table.
  --update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio UpdateDesignAtomicIndex --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio UpdateDesignAtomicIndex --skeleton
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
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio UpdateDesignAtomicIndex --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.id
    string    ID, which is a string
  data.value.name_en
    string    Indicates the English name of an atomic metric.
  data.value.name_ch
    string    Indicates the English name of an atomic metric.
  data.value.description
    string    Description.
  data.value.create_by
    string    Creator.
  data.value.cal_exp
    string    Calculation expression, for example, 'sum(${fact_column_id})', where **fact_column_id** indicates the ID of the referenced field in the fact table
  data.value.cal_fn_ids.[N]
    array<string>    Reference function ID, which is a string
  data.value.l1_id
    string    Subject area group ID, which is a read-only string
  data.value.l2_id
    string    Subject area ID. This parameter is read-only and does not need to be set during creation and update.
  data.value.l3_id
    string    Business object GUID, which is a string
  data.value.table_id
    string    Fact table ID, which is a string
  data.value.tb_name
    string    Name of a fact table.
  data.value.dw_type
    string    Data connection type, which corresponds to the type of the data warehouse where the table is located. The value can be **DWS**, **MRS_HIVE**, **POSTGRESQL**, **MRS_SPARK**, **CLICKHOUSE**, **MYSQL**, **ORACLE**, or **DORIS**.
  data.value.field_ids.[N]
    array<string>    Field ID, which is a string
  data.value.field_names.[N]
    array<string>    Field name.
  data.value.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.biz_type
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
  data.value.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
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
