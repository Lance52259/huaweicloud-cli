# CreateNewCase

This API is used to create a case (v2).

- Service: CPTS (CPTS)
- API Version: v1
- Request: `POST /v2/{{project_id}}/test-cases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --case_id
    optional    integer    body    case_id
  --case_info.description
    optional    string    body    Case description.
  --case_info.label_names.[N]
    optional    array<string>    body    Tags.
  --case_info.preparation
    optional    string    body    Preparations.
  --case_info.rank
    optional    integer    body    Case level (**0**: L0, **1**: L1, **2**: L2, **3**: L3, **4**: L4).
  --case_info.status_code
    optional    integer    body    Status (**0**: new; **5**: designing; **6**: testing; **7**: completed).
  --case_info.steps.[N].expect_result
    optional    string    body    Step description.
  --case_info.steps.[N].test_step
    optional    string    body    Expected result.
  --case_type
    optional    integer    body    case_type
  --collect_log_policy
    optional    integer    body    Log collection policy (**0**: request mode; **1**: case mode).
  --contents.[N].conditions
    optional    object    body    If the type is **202** (condition instruction), this field configures the condition.
  --contents.[N].content.[N].content.bitrate_type
    optional    integer    body    Resolution policy.
  --contents.[N].content.[N].content.body_type
    optional    integer    body    body_type
  --contents.[N].content.[N].content.bodys.[N]
    optional    array<object>    body    bodys
  --contents.[N].content.[N].content.check_end_length
    optional    object    body    Length of the data returned through TCP/UDP.
  --contents.[N].content.[N].content.check_end_str
    optional    object    body    End character returned through TCP/UDP.
  --contents.[N].content.[N].content.check_end_type
    optional    object    body    End type (**1**: data length; **2**: end character) returned through TCP/UDP.
  --contents.[N].content.[N].content.connect_timeout
    optional    integer    body    connect_timeout
  --contents.[N].content.[N].content.connect_type
    optional    integer    body    connect_type
  --contents.[N].content.[N].content.duration
    optional    integer    body    duration
  --contents.[N].content.[N].content.flv_url
    optional    string    body    FLV address.
  --contents.[N].content.[N].content.headers.[N].key
    optional    string    body    key
  --contents.[N].content.[N].content.headers.[N].value
    optional    string    body    value
  --contents.[N].content.[N].content.http_version
    optional    string    body    http_version
  --contents.[N].content.[N].content.method
    optional    string    body    method
  --contents.[N].content.[N].content.name
    optional    string    body    name
  --contents.[N].content.[N].content.protocol_type
    optional    integer    body    protocol_type
  --contents.[N].content.[N].content.retry_delay
    optional    integer    body    HLS retry delay.
  --contents.[N].content.[N].content.retry_time
    optional    integer    body    HLS retries.
  --contents.[N].content.[N].content.return_timeout
    optional    integer    body    return_timeout
  --contents.[N].content.[N].content.return_timeout_param
    optional    string    body    return_timeout_param
  --contents.[N].content.[N].content.rtmp_url
    optional    string    body    RTMP address.
  --contents.[N].content.[N].content.url
    optional    string    body    url
  --contents.[N].content.[N].content_type
    optional    integer    body    content_type
  --contents.[N].content_id
    optional    integer    body    Transaction ID. If the transaction ID is not **0**, the card is a transaction. If it is **0**, the card is not a transaction.
  --contents.[N].data
    optional    object    body    Data to which the loop and condition controller apply.
  --contents.[N].data_type
    optional    integer    body    Type (**0**: default request; **1**: data instruction; **201**: cycle instruction; **202**: condition instruction; **301**: rendezvous point).
  --contents.[N].index
    optional    integer    body    Sorting index.
  --contents.[N].is_disabled
    optional    boolean    body    Whether to disable the AW.
  --contents.[N].selected_temp_name
    optional    string    body    selected_temp_name
  --directory_id
    optional    integer    body    Directory ID of the case. This parameter is optional for APIs of earlier versions.
  --for_loop_params.[N]
    optional    array<object>    body    for_loop_params
  --increase_setting.[N]
    optional    array<object>    body    increase_setting
  --link_app_list.[N]
    optional    array<integer>    body    Associated full-link application list.
  --name
    optional    string    body    Case name.
  --setup_contents.[N].conditions
    optional    object    body    If the type is **202** (condition instruction), this field configures the condition.
  --setup_contents.[N].content.[N].content.bitrate_type
    optional    integer    body    Resolution policy.
  --setup_contents.[N].content.[N].content.body_type
    optional    integer    body    body_type
  --setup_contents.[N].content.[N].content.bodys.[N]
    optional    array<object>    body    bodys
  --setup_contents.[N].content.[N].content.check_end_length
    optional    object    body    Length of the data returned through TCP/UDP.
  --setup_contents.[N].content.[N].content.check_end_str
    optional    object    body    End character returned through TCP/UDP.
  --setup_contents.[N].content.[N].content.check_end_type
    optional    object    body    End type (**1**: data length; **2**: end character) returned through TCP/UDP.
  --setup_contents.[N].content.[N].content.connect_timeout
    optional    integer    body    connect_timeout
  --setup_contents.[N].content.[N].content.connect_type
    optional    integer    body    connect_type
  --setup_contents.[N].content.[N].content.duration
    optional    integer    body    duration
  --setup_contents.[N].content.[N].content.flv_url
    optional    string    body    FLV address.
  --setup_contents.[N].content.[N].content.headers.[N].key
    optional    string    body    key
  --setup_contents.[N].content.[N].content.headers.[N].value
    optional    string    body    value
  --setup_contents.[N].content.[N].content.http_version
    optional    string    body    http_version
  --setup_contents.[N].content.[N].content.method
    optional    string    body    method
  --setup_contents.[N].content.[N].content.name
    optional    string    body    name
  --setup_contents.[N].content.[N].content.protocol_type
    optional    integer    body    protocol_type
  --setup_contents.[N].content.[N].content.retry_delay
    optional    integer    body    HLS retry delay.
  --setup_contents.[N].content.[N].content.retry_time
    optional    integer    body    HLS retries.
  --setup_contents.[N].content.[N].content.return_timeout
    optional    integer    body    return_timeout
  --setup_contents.[N].content.[N].content.return_timeout_param
    optional    string    body    return_timeout_param
  --setup_contents.[N].content.[N].content.rtmp_url
    optional    string    body    RTMP address.
  --setup_contents.[N].content.[N].content.url
    optional    string    body    url
  --setup_contents.[N].content.[N].content_type
    optional    integer    body    content_type
  --setup_contents.[N].content_id
    optional    integer    body    Transaction ID. If the transaction ID is not **0**, the card is a transaction. If it is **0**, the card is not a transaction.
  --setup_contents.[N].data
    optional    object    body    Data to which the loop and condition controller apply.
  --setup_contents.[N].data_type
    optional    integer    body    Type (**0**: default request; **1**: data instruction; **201**: cycle instruction; **202**: condition instruction; **301**: rendezvous point).
  --setup_contents.[N].index
    optional    integer    body    Sorting index.
  --setup_contents.[N].is_disabled
    optional    boolean    body    Whether to disable the AW.
  --setup_contents.[N].selected_temp_name
    optional    string    body    selected_temp_name
  --sort
    optional    integer    body    Sorting field.
  --stages.[N].count
    optional    integer    body    Total transmission times.
  --stages.[N].current_tps
    optional    integer    body    Start TPS value.
  --stages.[N].current_user_num
    optional    integer    body    Start concurrency.
  --stages.[N].end_time
    optional    integer    body    End time.
  --stages.[N].issue_num
    optional    integer    body    Maximum concurrency.
  --stages.[N].loop_count
    optional    integer    body    Oscillation/surge times.
  --stages.[N].max_duration
    optional    integer    body    Peak duration in the surge mode.
  --stages.[N].maximum
    optional    integer    body    Maximum concurrency in the surge mode.
  --stages.[N].minimum
    optional    integer    body    Minimum concurrency in the surge mode.
  --stages.[N].name
    optional    string    body    Phase name.
  --stages.[N].operate_mode
    optional    integer    body    Pressure phase mode (**0**: by duration; **1**: by count).
  --stages.[N].peak_load_kpis.average_response_time.comparison
    optional    string    body    Comparison operator.
  --stages.[N].peak_load_kpis.average_response_time.value
    optional    integer    body    Comparison value.
  --stages.[N].peak_load_kpis.success_rate.comparison
    optional    string    body    Comparison operator.
  --stages.[N].peak_load_kpis.success_rate.value
    optional    integer    body    Comparison value.
  --stages.[N].pressure_mode
    optional    integer    body    Pressure mode (**0**: concurrent mode; **1**: TPS mode; **2**: high pressure mode; **3**: surge concurrency mode; **4**: surge TPS mode; **5**: flapping concurrency mode; **6**: flapping TPS mode; **7**: intelligent high pressure mode).
  --stages.[N].ramp_up
    optional    integer    body    Ramp up (in seconds) in the peakload mode.
  --stages.[N].start_time
    optional    integer    body    Start time.
  --stages.[N].step_duration
    optional    integer    body    Single-step execution duration in the intelligent peakload mode.
  --stages.[N].step_size
    optional    integer    body    Increase concurrency in the intelligent peakload mode.
  --stages.[N].time
    optional    integer    body    Duration, in seconds.
  --stages.[N].tps_value
    optional    integer    body    TPS value in TPS mode.
  --stages.[N].voltage_regulating_mode
    optional    integer    body    Pressure adjustment mode (**0**: automated; **1**: manual).
  --status
    optional    integer    body    Status (**0**: deleted; **1**: enabled; **2**: disabled).
  --temp_id
    optional    integer    body    temp_id
  --user_replicas
    optional    integer    body    Actuators.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPTS CreateNewCase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS CreateNewCase --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "case_id": 150,
    "case_info": {
      "description": "this is description",
      "label_names": [
        {}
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
    "collect_log_policy": 1,
    "contents": [
      {
        "conditions": "value",
        "content": [
          {
            "content": {
              "bitrate_type": 1,
              "body_type": 0,
              "bodys": [
                {}
              ],
              "check_end_length": "value",
              "check_end_str": "value",
              "check_end_type": "value",
              "connect_timeout": 5000,
              "connect_type": 1,
              "duration": 1,
              "flv_url": "value",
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
              "retry_delay": 1,
              "retry_time": 1,
              "return_timeout": 5000,
              "return_timeout_param": "value",
              "rtmp_url": "value",
              "url": "http://1.1.1.1"
            },
            "content_type": 2
          }
        ],
        "content_id": 0,
        "data": "value",
        "data_type": 0,
        "index": 0,
        "is_disabled": true,
        "selected_temp_name": "value"
      }
    ],
    "directory_id": 1,
    "for_loop_params": [
      {}
    ],
    "increase_setting": [
      {}
    ],
    "link_app_list": [
      {}
    ],
    "name": "1",
    "setup_contents": [
      {
        "conditions": "value",
        "content": [
          {
            "content": {
              "bitrate_type": 1,
              "body_type": 0,
              "bodys": [
                {}
              ],
              "check_end_length": "value",
              "check_end_str": "value",
              "check_end_type": "value",
              "connect_timeout": 5000,
              "connect_type": 1,
              "duration": 1,
              "flv_url": "value",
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
              "retry_delay": 1,
              "retry_time": 1,
              "return_timeout": 5000,
              "return_timeout_param": "value",
              "rtmp_url": "value",
              "url": "http://1.1.1.1"
            },
            "content_type": 2
          }
        ],
        "content_id": 0,
        "data": "value",
        "data_type": 0,
        "index": 0,
        "is_disabled": true,
        "selected_temp_name": "value"
      }
    ],
    "sort": 1,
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
    "user_replicas": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPTS CreateNewCase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Status code.
  json
    object    Response JSON.
  json.test_case_id
    integer    Case ID.
  message
    string    Response.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "json": {
    "test_case_id": 448480
  },
  "message": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
