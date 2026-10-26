# ListBizMetrics

Search for service indicator information by name, creator, and modification time.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/design/biz-metrics`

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
  --begin_time
    optional    string    query    Left boundary of time filtering. This parameter is used together with end_time. Only time range filtering is supported. Unilateral filtering is invalid. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --biz_catalog_id
    optional    string    query    ID of the service catalog to which the belongs.
  --create_by
    optional    string    query    Query by creator.
  --end_time
    optional    string    query    Right boundary for time filtering. This parameter is used together with begin_time to support only time range filtering. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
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

Run `hcloud DataArtsStudio ListBizMetrics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListBizMetrics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": "value",
    "biz_catalog_id": "value",
    "create_by": "value",
    "end_time": "value",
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
hcloud DataArtsStudio ListBizMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.total
    integer    Total number.
  data.value.records.[N].id
    string    ID, which is a string. This parameter is mandatory for update and is left empty for creation.
  data.value.records.[N].name
    string    Metric name.
  data.value.records.[N].code
    string    Indicator code, which is read-only.
  data.value.records.[N].name_alias
    string    Indicates the indicator alias.
  data.value.records.[N].biz_type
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
  data.value.records.[N].status
    string    Release status of an entity. This parameter is read-only and does not need to be set during creation and update.
    Options:
    - DRAFT: draft
    - PUBLISH_DEVELOPING: to be reviewed
    - PUBLISHED: released
    - OFFLINE_DEVELOPING: to be reviewed
    - OFFLINE: offline
    - REJECT: rejected
  data.value.records.[N].biz_catalog_id
    string    ID of the business architecture, which is a string
  data.value.records.[N].biz_catalog_path
    string    Path of the process architecture to which the process belongs. This parameter is read-only.
  data.value.records.[N].create_by
    string    Creator, which is read-only.
  data.value.records.[N].update_by
    string    Updater, which is read-only.
  data.value.records.[N].data_origin
    string    Data source.
  data.value.records.[N].unit
    string    Metering unit.
  data.value.records.[N].time_filters
    string    Statistical period (time limit).
  data.value.records.[N].dimensions
    string    Statistical dimension.
  data.value.records.[N].general_filters
    string    Statistical caliber and modifiers.
  data.value.records.[N].interval_type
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
  data.value.records.[N].apply_scenario
    string    Application scenarios
  data.value.records.[N].technical_metric
    string    Associated technical metric, which is an ID string
  data.value.records.[N].technical_metric_name
    string    Name of the associated technical indicator. This parameter is read-only.
  data.value.records.[N].technical_metric_type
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
  data.value.records.[N].measure
    string    Measurement object.
  data.value.records.[N].owner
    string    Indicator owner.
  data.value.records.[N].owner_department
    string    Indicator management department.
  data.value.records.[N].destination
    string    Set the purpose.
  data.value.records.[N].guid
    string    GUID after asset synchronization. This parameter is read-only.
  data.value.records.[N].definition
    string    Indicator definition.
  data.value.records.[N].expression
    string    Indicates the calculation formula.
  data.value.records.[N].remark
    string    Description.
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
  data.value.records.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.records.[N].l1
    string    Chinese name of the subject area group. This parameter is read-only and does not need to be set when you create or update a subject area group.
  data.value.records.[N].l2
    string    Chinese name of the subject area. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].l3
    string    Chinese name of the business object. This parameter is read-only and does not need to be set during creation and update.
  data.value.records.[N].biz_metric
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
  data.value.records.[N].self_defined_fields.[N].fd_name_ch
    string    Chinese name of a user-defined item.
  data.value.records.[N].self_defined_fields.[N].fd_name_en
    string    English name of a customized item.
  data.value.records.[N].self_defined_fields.[N].not_null
    boolean    Whether a parameter is mandatory.
  data.value.records.[N].self_defined_fields.[N].fd_value
    string    Attribute value
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": {
      "records": [
        {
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
