# UpdateTemp

This API is used to modify a transaction

- Service: CPTS (CPTS)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/templates/{{template_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --template_id
    required    integer    path    Transaction ID.
  --id
    required    integer    body    id
  --name
    required    string    body    name
  --project_id
    required    integer    body    project_id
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
    optional    integer    body    content_id
  --contents.[N].data
    optional    object    body    data
  --contents.[N].data_type
    optional    integer    body    data_type
  --contents.[N].index
    optional    integer    body    index
  --description
    optional    string    body    description
  --enable_pre
    optional    boolean    body    enable_pre
  --for_loop_params.[N]
    optional    array<object>    body    for_loop_params
  --temp_type
    optional    integer    body    temp_type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPTS UpdateTemp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS UpdateTemp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "contents": [
      {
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
        "index": 0
      }
    ],
    "description": "value",
    "enable_pre": false,
    "for_loop_params": [
      {}
    ],
    "id": 1,
    "name": "testTemp",
    "project_id": 1,
    "temp_type": 0
  },
  "path": {
    "project_id": "value",
    "template_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPTS UpdateTemp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
