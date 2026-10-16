# CountOverviews

Overview statistics.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/design/definitions/statistic`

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
hcloud DataArtsStudio CountOverviews --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.value.atomic_index.increase
    integer    Added this month.
  data.value.atomic_index.total
    integer    Total number.
  data.value.atomic_index.standard_coverage
    number    Standard coverage.
  data.value.derivative_index.increase
    integer    Added this month.
  data.value.derivative_index.total
    integer    Total number.
  data.value.derivative_index.standard_coverage
    number    Standard coverage.
  data.value.compound_metric.increase
    integer    Added this month.
  data.value.compound_metric.total
    integer    Total number.
  data.value.compound_metric.standard_coverage
    number    Standard coverage.
  data.value.biz_index.increase
    integer    Added this month.
  data.value.biz_index.total
    integer    Total number.
  data.value.biz_index.standard_coverage
    number    Standard coverage.
  data.value.dimension.increase
    integer    Added this month.
  data.value.dimension.total
    integer    Total number.
  data.value.dimension.standard_coverage
    number    Standard coverage.
  data.value.condition_group.increase
    integer    Added this month.
  data.value.condition_group.total
    integer    Total number.
  data.value.condition_group.standard_coverage
    number    Standard coverage.
  data.value.time_condition.increase
    integer    Added this month.
  data.value.time_condition.total
    integer    Total number.
  data.value.time_condition.standard_coverage
    number    Standard coverage.
  data.value.common_condition.increase
    integer    Added this month.
  data.value.common_condition.total
    integer    Total number.
  data.value.common_condition.standard_coverage
    number    Standard coverage.
  data.value.dimension_logic_table.increase
    integer    Added this month.
  data.value.dimension_logic_table.total
    integer    Total number.
  data.value.dimension_logic_table.standard_coverage
    number    Standard coverage.
  data.value.fact_logic_table.increase
    integer    Added this month.
  data.value.fact_logic_table.total
    integer    Total number.
  data.value.fact_logic_table.standard_coverage
    number    Standard coverage.
  data.value.aggregation_logic_table.increase
    integer    Added this month.
  data.value.aggregation_logic_table.total
    integer    Total number.
  data.value.aggregation_logic_table.standard_coverage
    number    Standard coverage.
  data.value.data_standard.increase
    integer    Added this month.
  data.value.data_standard.total
    integer    Total number.
  data.value.data_standard.standard_coverage
    number    Standard coverage.
  data.value.table_model.increase
    integer    Added this month.
  data.value.table_model.total
    integer    Total number.
  data.value.table_model.standard_coverage
    number    Standard coverage.
  data.value.lookup_table.increase
    integer    Added this month.
  data.value.lookup_table.total
    integer    Total number.
  data.value.lookup_table.standard_coverage
    number    Standard coverage.
  data.value.pending_review
    integer    Waiting for my review.
  data.value.my_applications
    integer    My Application.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": {
      "aggregation_logic_table": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "atomic_index": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "biz_index": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "common_condition": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "compound_metric": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "condition_group": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "data_standard": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "derivative_index": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "dimension": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "dimension_logic_table": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "fact_logic_table": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "lookup_table": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "my_applications": 0,
      "pending_review": 0,
      "table_model": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
      },
      "time_condition": {
        "increase": 0,
        "standard_coverage": 0,
        "total": 0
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
