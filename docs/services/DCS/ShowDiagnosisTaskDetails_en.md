# ShowDiagnosisTaskDetails

This API is used to query details about a diagnosis report based on the report ID.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/diagnosis/{{report_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --report_id
    required    string    path    Diagnosis report ID.
```

## Examples

```bash
hcloud DCS ShowDiagnosisTaskDetails --cli-profile=profileName --project_id=value --report_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  abnormal_item_sum
    integer    Total number of abnormal diagnosis items.
  failed_item_sum
    integer    Total number of failed diagnosis items.
  diagnosis_node_report_list.[N].node_ip
    string    Node IP address. Example: 192.168.0.234:6379
  diagnosis_node_report_list.[N].az_code
    string    Code of the AZ where the node is.
  diagnosis_node_report_list.[N].group_name
    string    Name of the shard where the node is.
  diagnosis_node_report_list.[N].abnormal_sum
    integer    Total number of abnormal diagnosis items.
  diagnosis_node_report_list.[N].failed_sum
    integer    Total number of failed diagnosis items.
  diagnosis_node_report_list.[N].role
    string    Role of the node.
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].name
    string    Diagnosis dimension name.
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].abnormal_num
    integer    Total number of abnormal diagnosis items.
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].failed_num
    integer    Total number of failed diagnosis items.
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].diagnosis_item_list.[N].name
    string    Diagnosis item name.
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].diagnosis_item_list.[N].cause_ids.[N].id
    integer    Conclusion ID.
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].diagnosis_item_list.[N].cause_ids.[N].params.{*}
    string    Conclusion parameters.
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].diagnosis_item_list.[N].impact_ids.[N].id
    integer    Conclusion ID.
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].diagnosis_item_list.[N].impact_ids.[N].params.{*}
    string    Conclusion parameters.
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].diagnosis_item_list.[N].advice_ids.[N].id
    integer    Conclusion ID.
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].diagnosis_item_list.[N].advice_ids.[N].params.{*}
    string    Conclusion parameters.
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].diagnosis_item_list.[N].result
    string    Diagnosis results.
  diagnosis_node_report_list.[N].command_time_taken_list.total_num
    integer    Total number of times that commands are executed.
  diagnosis_node_report_list.[N].command_time_taken_list.total_usec_sum
    number    Total duration of command execution.
  diagnosis_node_report_list.[N].command_time_taken_list.result
    string    Command execution latency result.
  diagnosis_node_report_list.[N].command_time_taken_list.command_list.[N].calls_sum
    integer    Number of calls.
  diagnosis_node_report_list.[N].command_time_taken_list.command_list.[N].usec_sum
    number    Total time consumed.
  diagnosis_node_report_list.[N].command_time_taken_list.command_list.[N].command_name
    string    Command name.
  diagnosis_node_report_list.[N].command_time_taken_list.command_list.[N].per_usec
    string    Duration percentage.
  diagnosis_node_report_list.[N].command_time_taken_list.command_list.[N].average_usec
    number    Average duration of calls.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "abnormal_item_sum": 1,
  "diagnosis_node_report_list": [
    {
      "abnormal_sum": 1,
      "az_code": "cn-north-4a",
      "command_time_taken_list": {
        "command_list": [
          {
            "average_usec": 0.063,
            "calls_sum": 329,
            "command_name": "info",
            "per_usec": "68.61%",
            "usec_sum": 20.732
          },
          {
            "average_usec": 0.001,
            "calls_sum": 1788,
            "command_name": "ping",
            "per_usec": "5.91%",
            "usec_sum": 1.787
          },
          {
            "average_usec": 0.013,
            "calls_sum": 2,
            "command_name": "config",
            "per_usec": "0.08%",
            "usec_sum": 0.025
          },
          {
            "average_usec": 0.003,
            "calls_sum": 60,
            "command_name": "slowlog",
            "per_usec": "0.62%",
            "usec_sum": 0.186
          },
          {
            "average_usec": 0.004,
            "calls_sum": 1764,
            "command_name": "publish",
            "per_usec": "24.77%",
            "usec_sum": 7.485
          }
        ],
        "error_code": null,
        "result": "succeed",
        "total_num": 5,
        "total_usec_sum": 30.215
      },
      "diagnosis_dimension_list": [
        {
          "abnormal_num": 0,
          "diagnosis_item_list": [
            {
              "advice_ids": null,
              "cause_ids": null,
              "error_code": null,
              "impact_ids": null,
              "name": "cpu_usage",
              "result": "normal"
            },
            {
              "advice_ids": null,
              "cause_ids": null,
              "error_code": null,
              "impact_ids": null,
              "name": "time_consuming_commands",
              "result": "normal"
            }
          ],
          "failed_num": 0,
          "name": "load"
        },
        {
          "abnormal_num": 1,
          "diagnosis_item_list": [
            {
              "advice_ids": [
                {
                  "id": 4,
                  "params": null
                }
              ],
              "cause_ids": [
                {
                  "id": 7,
                  "params": null
                }
              ],
              "error_code": null,
              "impact_ids": [
                {
                  "id": 3,
                  "params": null
                }
              ],
              "name": "inner_memory_fragmentation",
              "result": "normal"
            },
            {
              "advice_ids": null,
              "cause_ids": null,
              "error_code": null,
              "impact_ids": null,
              "name": "persistence",
              "result": "normal"
            },
            {
              "advice_ids": null,
              "cause_ids": null,
              "error_code": null,
              "impact_ids": null,
              "name": "centralized_expiration",
              "result": "normal"
            },
            {
              "advice_ids": null,
              "cause_ids": null,
              "error_code": null,
              "impact_ids": null,
              "name": "memory_usage",
              "result": "normal"
            },
            {
              "advice_ids": null,
              "cause_ids": null,
              "error_code": null,
              "impact_ids": null,
              "name": "hit_ratio",
              "result": "normal"
            }
          ],
          "failed_num": 0,
          "name": "storage"
        },
        {
          "abnormal_num": 0,
          "diagnosis_item_list": [
            {
              "advice_ids": null,
              "cause_ids": null,
              "error_code": null,
              "impact_ids": null,
              "name": "connection_num",
              "result": "normal"
            },
            {
              "advice_ids": null,
              "cause_ids": null,
              "error_code": null,
              "impact_ids": null,
              "name": "rx_controlled",
              "result": "normal"
            }
          ],
          "failed_num": 0,
          "name": "network"
        }
      ],
      "failed_sum": 0,
      "group_name": "group-0",
      "node_ip": "192.168.0.170:6379",
      "role": "master"
    }
  ],
  "failed_item_sum": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
