# ShowCase

This API is used to query a case.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `GET /v2/{{project_id}}/test-cases/{{case_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --case_id
    required    integer    path    Case ID.
```

## Examples

```bash
hcloud CPTS ShowCase --cli-profile=profileName --project_id=value --case_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Status code.
  message
    string    Response.
  test_case
    string    Case details.
  test_case.case_id
    integer    case_id
  test_case.case_info
    string    Text case information.
  test_case.case_info.description
    string    Case description.
  test_case.case_info.label_names
    array    Tags.
  test_case.case_info.preparation
    string    Preparations.
  test_case.case_info.rank
    integer    Case level (**0**: L0, **1**: L1, **2**: L2, **3**: L3, **4**: L4).
  test_case.case_info.status_code
    integer    Status (**0**: new; **5**: designing; **6**: testing; **7**: completed).
  test_case.case_info.steps
    array    Procedure.
  test_case.case_info.steps.expect_result
    string    Step description.
  test_case.case_info.steps.test_step
    string    Expected result.
  test_case.case_type
    integer    case_type
  test_case.collect_log_policy
    integer    Log collection policy (**0**: request mode; **1**: case mode).
  test_case.contents
    array    contents
  test_case.contents.conditions
    object    If the type is **202** (condition instruction), this field configures the condition.
  test_case.contents.content
    array    content
  test_case.contents.content.content
    string    content
  test_case.contents.content.content.bitrate_type
    integer    Resolution policy.
  test_case.contents.content.content.body_type
    integer    body_type
  test_case.contents.content.content.bodys
    array    bodys
  test_case.contents.content.content.check_end_length
    object    Length of the data returned through TCP/UDP.
  test_case.contents.content.content.check_end_str
    object    End character returned through TCP/UDP.
  test_case.contents.content.content.check_end_type
    object    End type (**1**: data length; **2**: end character) returned through TCP/UDP.
  test_case.contents.content.content.connect_timeout
    integer    connect_timeout
  test_case.contents.content.content.connect_type
    integer    connect_type
  test_case.contents.content.content.duration
    integer    duration
  test_case.contents.content.content.flv_url
    string    FLV address.
  test_case.contents.content.content.headers
    array    headers
  test_case.contents.content.content.headers.key
    string    key
  test_case.contents.content.content.headers.value
    string    value
  test_case.contents.content.content.http_version
    string    http_version
  test_case.contents.content.content.method
    string    method
  test_case.contents.content.content.name
    string    name
  test_case.contents.content.content.protocol_type
    integer    protocol_type
  test_case.contents.content.content.retry_delay
    integer    HLS retry delay.
  test_case.contents.content.content.retry_time
    integer    HLS retries.
  test_case.contents.content.content.return_timeout
    integer    return_timeout
  test_case.contents.content.content.return_timeout_param
    string    return_timeout_param
  test_case.contents.content.content.rtmp_url
    string    RTMP address.
  test_case.contents.content.content.url
    string    url
  test_case.contents.content.content_type
    integer    content_type
  test_case.contents.content_id
    integer    Transaction ID. If the transaction ID is not **0**, the card is a transaction. If it is **0**, the card is not a transaction.
  test_case.contents.data
    object    Data to which the loop and condition controller apply.
  test_case.contents.data_type
    integer    Type (**0**: default request; **1**: data instruction; **201**: cycle instruction; **202**: condition instruction; **301**: rendezvous point).
  test_case.contents.index
    integer    Sorting index.
  test_case.contents.is_disabled
    boolean    Whether to disable the AW.
  test_case.contents.selected_temp_name
    string    selected_temp_name
  test_case.directory_id
    integer    Directory ID of the case. This parameter is optional for APIs of earlier versions.
  test_case.for_loop_params
    array    for_loop_params
  test_case.increase_setting
    array    increase_setting
  test_case.link_app_list
    array    Associated full-link application list.
  test_case.name
    string    Case name.
  test_case.setup_contents
    array    Preparations.
  test_case.setup_contents.conditions
    object    If the type is **202** (condition instruction), this field configures the condition.
  test_case.setup_contents.content
    array    content
  test_case.setup_contents.content.content
    string    content
  test_case.setup_contents.content.content.bitrate_type
    integer    Resolution policy.
  test_case.setup_contents.content.content.body_type
    integer    body_type
  test_case.setup_contents.content.content.bodys
    array    bodys
  test_case.setup_contents.content.content.check_end_length
    object    Length of the data returned through TCP/UDP.
  test_case.setup_contents.content.content.check_end_str
    object    End character returned through TCP/UDP.
  test_case.setup_contents.content.content.check_end_type
    object    End type (**1**: data length; **2**: end character) returned through TCP/UDP.
  test_case.setup_contents.content.content.connect_timeout
    integer    connect_timeout
  test_case.setup_contents.content.content.connect_type
    integer    connect_type
  test_case.setup_contents.content.content.duration
    integer    duration
  test_case.setup_contents.content.content.flv_url
    string    FLV address.
  test_case.setup_contents.content.content.headers
    array    headers
  test_case.setup_contents.content.content.headers.key
    string    key
  test_case.setup_contents.content.content.headers.value
    string    value
  test_case.setup_contents.content.content.http_version
    string    http_version
  test_case.setup_contents.content.content.method
    string    method
  test_case.setup_contents.content.content.name
    string    name
  test_case.setup_contents.content.content.protocol_type
    integer    protocol_type
  test_case.setup_contents.content.content.retry_delay
    integer    HLS retry delay.
  test_case.setup_contents.content.content.retry_time
    integer    HLS retries.
  test_case.setup_contents.content.content.return_timeout
    integer    return_timeout
  test_case.setup_contents.content.content.return_timeout_param
    string    return_timeout_param
  test_case.setup_contents.content.content.rtmp_url
    string    RTMP address.
  test_case.setup_contents.content.content.url
    string    url
  test_case.setup_contents.content.content_type
    integer    content_type
  test_case.setup_contents.content_id
    integer    Transaction ID. If the transaction ID is not **0**, the card is a transaction. If it is **0**, the card is not a transaction.
  test_case.setup_contents.data
    object    Data to which the loop and condition controller apply.
  test_case.setup_contents.data_type
    integer    Type (**0**: default request; **1**: data instruction; **201**: cycle instruction; **202**: condition instruction; **301**: rendezvous point).
  test_case.setup_contents.index
    integer    Sorting index.
  test_case.setup_contents.is_disabled
    boolean    Whether to disable the AW.
  test_case.setup_contents.selected_temp_name
    string    selected_temp_name
  test_case.sort
    integer    Sorting field.
  test_case.stages
    array    stages
  test_case.stages.count
    integer    Total transmission times.
  test_case.stages.current_tps
    integer    Start TPS value.
  test_case.stages.current_user_num
    integer    Start concurrency.
  test_case.stages.end_time
    integer    End time.
  test_case.stages.issue_num
    integer    Maximum concurrency.
  test_case.stages.loop_count
    integer    Oscillation/surge times.
  test_case.stages.max_duration
    integer    Peak duration in the surge mode.
  test_case.stages.maximum
    integer    Maximum concurrency in the surge mode.
  test_case.stages.minimum
    integer    Minimum concurrency in the surge mode.
  test_case.stages.name
    string    Phase name.
  test_case.stages.operate_mode
    integer    Pressure phase mode (**0**: by duration; **1**: by count).
  test_case.stages.peak_load_kpis
    string    Expected KPI.
  test_case.stages.peak_load_kpis.average_response_time
    string    Average response time.
  test_case.stages.peak_load_kpis.average_response_time.comparison
    string    Comparison operator.
  test_case.stages.peak_load_kpis.average_response_time.value
    integer    Comparison value.
  test_case.stages.peak_load_kpis.success_rate
    string    Success rate.
  test_case.stages.peak_load_kpis.success_rate.comparison
    string    Comparison operator.
  test_case.stages.peak_load_kpis.success_rate.value
    integer    Comparison value.
  test_case.stages.pressure_mode
    integer    Pressure mode (**0**: concurrent mode; **1**: TPS mode; **2**: high pressure mode; **3**: surge concurrency mode; **4**: surge TPS mode; **5**: flapping concurrency mode; **6**: flapping TPS mode; **7**: intelligent high pressure mode).
  test_case.stages.ramp_up
    integer    Ramp up (in seconds) in the peakload mode.
  test_case.stages.start_time
    integer    Start time.
  test_case.stages.step_duration
    integer    Single-step execution duration in the intelligent peakload mode.
  test_case.stages.step_size
    integer    Increase concurrency in the intelligent peakload mode.
  test_case.stages.time
    integer    Duration, in seconds.
  test_case.stages.tps_value
    integer    TPS value in TPS mode.
  test_case.stages.voltage_regulating_mode
    integer    Pressure adjustment mode (**0**: automated; **1**: manual).
  test_case.status
    integer    Status (**0**: deleted; **1**: enabled; **2**: disabled).
  test_case.temp_id
    integer    temp_id
  test_case.user_replicas
    integer    Actuators.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "string",
  "message": "string",
  "test_case": {
    "case_id": 150,
    "case_info": {
      "description": "this is description",
      "label_names": [
        "label1"
      ],
      "preparation": "this is prerequisites",
      "rank": 1,
      "status_code": 0,
      "steps": [
        {
          "expect_result": "response status code 200",
          "test_step": "this is test steps"
        }
      ]
    },
    "case_type": 0,
    "collect_log_policy": 0,
    "contents": [
      {
        "conditions": {},
        "content": [
          {
            "content": {
              "bitrate_type": 0,
              "body_type": 0,
              "bodys": [
                {}
              ],
              "check_end_length": {},
              "check_end_str": {},
              "check_end_type": {},
              "connect_timeout": 5000,
              "connect_type": 1,
              "duration": 0,
              "flv_url": "string",
              "headers": [
                {
                  "key": "Content-Type",
                  "value": "application/json"
                }
              ],
              "http_version": "HTTP/1.1",
              "method": "GET",
              "name": "Msg-fe27",
              "protocol_type": 1,
              "retry_delay": 0,
              "retry_time": 0,
              "return_timeout": 5000,
              "return_timeout_param": "string",
              "rtmp_url": "string",
              "url": "http://1.1.1.1"
            },
            "content_type": 2
          }
        ],
        "content_id": 0,
        "data": {},
        "data_type": 0,
        "index": 0,
        "is_disabled": true,
        "selected_temp_name": "string"
      }
    ],
    "directory_id": 0,
    "for_loop_params": [
      {}
    ],
    "increase_setting": [
      {}
    ],
    "link_app_list": [
      0
    ],
    "name": "1",
    "setup_contents": [
      {
        "conditions": {},
        "content": [
          {
            "content": {
              "bitrate_type": 0,
              "body_type": 0,
              "bodys": [
                {}
              ],
              "check_end_length": {},
              "check_end_str": {},
              "check_end_type": {},
              "connect_timeout": 5000,
              "connect_type": 1,
              "duration": 0,
              "flv_url": "string",
              "headers": [
                {
                  "key": "Content-Type",
                  "value": "application/json"
                }
              ],
              "http_version": "HTTP/1.1",
              "method": "GET",
              "name": "Msg-fe27",
              "protocol_type": 1,
              "retry_delay": 0,
              "retry_time": 0,
              "return_timeout": 5000,
              "return_timeout_param": "string",
              "rtmp_url": "string",
              "url": "http://1.1.1.1"
            },
            "content_type": 2
          }
        ],
        "content_id": 0,
        "data": {},
        "data_type": 0,
        "index": 0,
        "is_disabled": true,
        "selected_temp_name": "string"
      }
    ],
    "sort": 0,
    "stages": [
      {
        "count": 1,
        "current_tps": 1,
        "current_user_num": 10,
        "end_time": 0,
        "issue_num": 10,
        "loop_count": 2,
        "max_duration": 30,
        "maximum": 3,
        "minimum": 1,
        "name": "Stage-f1u1",
        "operate_mode": 0,
        "peak_load_kpis": {
          "average_response_time": {
            "comparison": "\u003c=",
            "value": 60000
          },
          "success_rate": {
            "comparison": "\u003c=",
            "value": 60000
          }
        },
        "pressure_mode": 0,
        "ramp_up": 30,
        "start_time": 0,
        "step_duration": 30,
        "step_size": 1,
        "time": 60,
        "tps_value": 1,
        "voltage_regulating_mode": 0
      }
    ],
    "status": 1,
    "temp_id": 0,
    "user_replicas": 0
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
