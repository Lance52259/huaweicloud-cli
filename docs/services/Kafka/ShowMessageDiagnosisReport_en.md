# ShowMessageDiagnosisReport

This API is used to query diagnosis report details.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/kafka/instances/{{instance_id}}/message-diagnosis/{{report_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --report_id
    required    string    path    Message stack diagnosis report ID.
```

## Examples

```bash
hcloud Kafka ShowMessageDiagnosisReport --cli-profile=profileName --project_id=value --instance_id=value --report_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  abnormal_item_num
    integer    Total number of exceptions found in the diagnosis.
  failed_item_num
    integer    Total number of failed diagnosis items.
  normal_item_num
    integer    Total number of normal diagnosis items.
  diagnosis_dimension_list.[N].name
    string    Diagnosis dimension name.
  diagnosis_dimension_list.[N].abnormal_num
    integer    Total number of abnormal items in this diagnosis dimension.
  diagnosis_dimension_list.[N].failed_num
    integer    Total number of failed items in this diagnosis dimension.
  diagnosis_dimension_list.[N].diagnosis_item_list.[N].name
    string    Diagnosis item name.
  diagnosis_dimension_list.[N].diagnosis_item_list.[N].result
    string    Diagnosis result.
  diagnosis_dimension_list.[N].diagnosis_item_list.[N].cause_ids.[N].id
    integer    Diagnosis conclusion ID.
  diagnosis_dimension_list.[N].diagnosis_item_list.[N].cause_ids.[N].params.{*}
    string    Diagnosis conclusion parameters.
  diagnosis_dimension_list.[N].diagnosis_item_list.[N].advice_ids.[N].id
    integer    Diagnosis conclusion ID.
  diagnosis_dimension_list.[N].diagnosis_item_list.[N].advice_ids.[N].params.{*}
    string    Diagnosis conclusion parameters.
  diagnosis_dimension_list.[N].diagnosis_item_list.[N].partitions.[N]
    array<integer>    Partitions affected by the diagnosis exceptions.
  diagnosis_dimension_list.[N].diagnosis_item_list.[N].failed_partitions.[N]
    array<integer>    Partitions that failed to be diagnosed.
  diagnosis_dimension_list.[N].diagnosis_item_list.[N].broker_ids.[N]
    array<integer>    Brokers affected by the diagnosis exceptions.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "abnormal_item_num": 2,
  "diagnosis_dimension_list": [
    {
      "abnormal_num": 1,
      "diagnosis_item_list": [
        {
          "advice_ids": [
            {
              "id": 1,
              "params": {}
            }
          ],
          "broker_ids": [
            1,
            2,
            3
          ],
          "cause_ids": [
            {
              "id": 1,
              "params": {
                "ERROR_CODE": "[1,2,3]",
                "THRESHOLD": "90"
              }
            }
          ],
          "failed_partitions": [
            4,
            5,
            6
          ],
          "name": "fetch_error",
          "partitions": [
            1,
            2,
            3
          ],
          "result": "abnormal"
        }
      ],
      "failed_num": 1,
      "name": "server"
    }
  ],
  "failed_item_num": 2,
  "normal_item_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
