# BatchOffline

Bring offline in batches.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/design/approvals/batch-offline`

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
  --approver_user_id
    required    string    body    Approver ID.
  --approver_user_name
    required    string    body    Approver name.
  --biz_infos.[N].biz_id
    required    string    body    Business ID, which is a string
  --biz_infos.[N].biz_type
    required    string    body    Business entity type.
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
  --biz_infos.[N].env_type
    optional    string    body    Type of the development and production environment.
    Options:
    - INVALID_TYPE: invalid environment
    - DEV_TYPE: development environment
    - PROD_TYPE: production environment
    - DEV_PROD_TYPE: development and production environment
  --email
    optional    string    body    Email address of the approver. This parameter is set only when the approver is created.
  --env_type
    optional    string    body    Type of the development and production environment.
    Options:
    - INVALID_TYPE: invalid environment
    - DEV_TYPE: development environment
    - PROD_TYPE: production environment
    - DEV_PROD_TYPE: development and production environment
  --fast_approval
    optional    boolean    body    Quick approval, which is an informal scenario and is used for quick experience. This function is provided only when the current user has the approval permission.
  --schedule_time
    optional    string    body    Job scheduling time. For example, 30_18, indicating 18:30.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio BatchOffline --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio BatchOffline --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "approver_user_id": "string",
    "approver_user_name": "string",
    "biz_infos": [
      {
        "biz_id": "string",
        "biz_type": "TABLE_MODE",
        "env_type": "INVALID_TYPE"
      }
    ],
    "email": "string",
    "env_type": "INVALID_TYPE",
    "fast_approval": true,
    "schedule_time": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio BatchOffline --cli-profile=profileName --cli-jsonInput=request.json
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
### Error response example (HTTP 404)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
