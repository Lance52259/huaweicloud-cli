# CreateBizMetric

Create a service indicator.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/design/biz-metrics`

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
  --biz_catalog_id
    required    string    body    ID of the business architecture, which is a string
  --definition
    required    string    body    Indicator definition.
  --destination
    required    string    body    Set the purpose.
  --expression
    required    string    body    Indicates the calculation formula.
  --interval_type
    required    string    body    Refresh frequency.
    Options:
    - MINUTE: every minute
    - HOUR: every hour
    - DAY: every day
    - WEEK: weekly
    - MONTH: every month
    - YEAR: every year
    - REAL_TIME: real-time
    - HALF_HOUR: every half an hour
    - QUART: every 15 minutes
    - DOUBLE_WEEK: every two weeks
    - HALF_YEAR: every half year
    - HALF_DAY: every half day
  --name
    required    string    body    Metric name.
  --owner
    required    string    body    Indicator owner.
  --owner_department
    required    string    body    Indicator management department.
  --time_filters
    required    string    body    Statistical period (time limit).
  --apply_scenario
    optional    string    body    Application scenarios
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
  --biz_catalog_path
    optional    string    body    Path of the process architecture to which the process belongs. This parameter is read-only.
  --biz_metric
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
  --code
    optional    string    body    Indicator code, which is read-only.
  --create_by
    optional    string    body    Creator, which is read-only.
  --create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --data_origin
    optional    string    body    Data source.
  --dimensions
    optional    string    body    Statistical dimension.
  --general_filters
    optional    string    body    Statistical caliber and modifiers.
  --guid
    optional    string    body    GUID after asset synchronization. This parameter is read-only.
  --id
    optional    string    body    ID, which is a string. This parameter is mandatory for update and is left empty for creation.
  --l1
    optional    string    body    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  --l2
    optional    string    body    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  --l3
    optional    string    body    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  --measure
    optional    string    body    Measurement object.
  --name_alias
    optional    string    body    Indicates the indicator alias.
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
  --remark
    optional    string    body    Description.
  --self_defined_fields.[N].fd_name_ch
    optional    string    body    Chinese name of a user-defined item.
  --self_defined_fields.[N].fd_name_en
    optional    string    body    English name of a customized item.
  --self_defined_fields.[N].fd_value
    optional    string    body    Attribute value
  --self_defined_fields.[N].not_null
    optional    boolean    body    Whether a parameter is mandatory.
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
  --technical_metric
    optional    string    body    Associated technical metric, which is an ID string
  --technical_metric_name
    optional    string    body    Name of the associated technical indicator. This parameter is read-only.
  --technical_metric_type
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
  --unit
    optional    string    body    Metering unit.
  --update_by
    optional    string    body    Updater, which is read-only.
  --update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio CreateBizMetric --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateBizMetric --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apply_scenario": "value",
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
    "biz_catalog_id": "value",
    "biz_catalog_path": "value",
    "biz_metric": "value",
    "biz_type": "value",
    "code": "value",
    "create_by": "value",
    "create_time": "value",
    "data_origin": "value",
    "definition": "value",
    "destination": "value",
    "dimensions": "value",
    "expression": "value",
    "general_filters": "value",
    "guid": "value",
    "id": "value",
    "interval_type": "value",
    "l1": "value",
    "l2": "value",
    "l3": "value",
    "measure": "value",
    "name": "value",
    "name_alias": "value",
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
    "owner": "value",
    "owner_department": "value",
    "remark": "value",
    "self_defined_fields": [
      {
        "fd_name_ch": "value",
        "fd_name_en": "value",
        "fd_value": "value",
        "not_null": true
      }
    ],
    "status": "value",
    "summary_status": "value",
    "technical_metric": "value",
    "technical_metric_name": "value",
    "technical_metric_type": "value",
    "time_filters": "value",
    "unit": "value",
    "update_by": "value",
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
hcloud DataArtsStudio CreateBizMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.id
    string    ID, which is a string. This parameter is mandatory for update and is left empty for creation.
  data.value.name
    string    Metric name.
  data.value.code
    string    Indicator code, which is read-only.
  data.value.name_alias
    string    Indicates the indicator alias.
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
  data.value.status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.biz_catalog_id
    string    ID of the business architecture, which is a string
  data.value.biz_catalog_path
    string    Path of the process architecture to which the process belongs. This parameter is read-only.
  data.value.create_by
    string    Creator, which is read-only.
  data.value.update_by
    string    Updater, which is read-only.
  data.value.data_origin
    string    Data source.
  data.value.unit
    string    Metering unit.
  data.value.time_filters
    string    Statistical period (time limit).
  data.value.dimensions
    string    Statistical dimension.
  data.value.general_filters
    string    Statistical caliber and modifiers.
  data.value.interval_type
    string    Refresh frequency.
    Options:
    - MINUTE: every minute
    - HOUR: every hour
    - DAY: every day
    - WEEK: weekly
    - MONTH: every month
    - YEAR: every year
    - REAL_TIME: real-time
    - HALF_HOUR: every half an hour
    - QUART: every 15 minutes
    - DOUBLE_WEEK: every two weeks
    - HALF_YEAR: every half year
    - HALF_DAY: every half day
  data.value.apply_scenario
    string    Application scenarios
  data.value.technical_metric
    string    Associated technical metric, which is an ID string
  data.value.technical_metric_name
    string    Name of the associated technical indicator. This parameter is read-only.
  data.value.technical_metric_type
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
  data.value.measure
    string    Measurement object.
  data.value.owner
    string    Indicator owner.
  data.value.owner_department
    string    Indicator management department.
  data.value.destination
    string    Set the purpose.
  data.value.guid
    string    GUID after asset synchronization. This parameter is read-only.
  data.value.definition
    string    Indicator definition.
  data.value.expression
    string    Indicates the calculation formula.
  data.value.remark
    string    Description.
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
  data.value.biz_metric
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
  data.value.self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.self_defined_fields.[N].fd_value
    string    Attribute value
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": {
      "apply_scenario": "",
      "biz_catalog_id": "1029701703198519304",
      "code": "ZB000000",
      "data_origin": "",
      "definition": "example",
      "destination": "example",
      "dimensions": "Company",
      "expression": "a+b+c",
      "general_filters": "example",
      "id": "1036590187955851264",
      "interval_type": "DAY",
      "measure": "",
      "name": "Service Indicator Instance",
      "name_alias": "bizMetricDemo",
      "owner": "tester",
      "owner_department": "testDep",
      "remark": "example",
      "technical_metric": 1036590187955851745,
      "time_filters": "Day",
      "unit": ""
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
