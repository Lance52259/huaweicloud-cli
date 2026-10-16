# UpdateTemp

This API is used to modify a transaction

- Service: CPTS (CPTS)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/templates/{{template_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CPTS UpdateTemp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS UpdateTemp --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "contents": [
      {
        "content": [
          {
            "content": {
              "bitrate_type": 1,
              "body_type": 1,
              "bodys": [
                {}
              ],
              "check_end_length": "value",
              "check_end_str": "value",
              "check_end_type": "value",
              "connect_timeout": 1,
              "connect_type": 1,
              "duration": 1,
              "flv_url": "value",
              "headers": [
                {
                  "key": "value",
                  "value": "value"
                }
              ],
              "http_version": "value",
              "method": "value",
              "name": "value",
              "protocol_type": 1,
              "retry_delay": 1,
              "retry_time": 1,
              "return_timeout": 1,
              "return_timeout_param": "value",
              "rtmp_url": "value",
              "url": "value"
            },
            "content_type": 1
          }
        ],
        "content_id": 1,
        "data": "value",
        "data_type": 1,
        "index": 1
      }
    ],
    "description": "value",
    "enable_pre": true,
    "for_loop_params": [
      {}
    ],
    "id": 1,
    "name": "value",
    "project_id": 1,
    "temp_type": 1
  },
  "path": {
    "project_id": "value",
    "template_id": 1
  }
}
```

```bash
hcloud CPTS UpdateTemp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
