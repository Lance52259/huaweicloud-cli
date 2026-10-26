# ShowSpanSearch

This API is used to query span data.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/view/trace/span-search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --biz_id
    required    integer    body    Application ID.
  --region
    required    string    body    Region name.
  --app_id
    optional    integer    body    Component ID.
  --biz_code
    optional    string    body    Status code collected.
  --class_name
    optional    string    body    Class name.
  --code
    optional    integer    body    Status code, which is valid for HTTP invocation.
  --codes.[N]
    optional    array<integer>    body    Status codes in string format. Multiple status codes can be queried at a time.
  --contain_tags_content
    optional    boolean    body    Whether the search result contains tag details.
  --domain_id
    optional    integer    body    Tenant ID.
  --end_time_string
    optional    string    body    End time.
  --env_id
    optional    integer    body    Environment ID.
  --error_reasons
    optional    string    body    Error type.
  --global_path
    optional    string    body    Path that a virtual trace ID passes through.
  --global_trace_id
    optional    string    body    Virtual trace ID, which may correspond to multiple actual trace IDs. The virtual trace ID will be transferred from the beginning to the end.
  --has_error
    optional    boolean    body    Whether an error occurs.
  --http_method
    optional    string    body    http_method in tags. Only the URL monitoring item has this parameter.
  --instance_id
    optional    integer    body    Instance ID.
  --is_async
    optional    boolean    body    Whether the invocation is asynchronous.
  --order_param.field
    optional    string    body    timeUsed: response time. startTime: generation time.
  --order_param.order
    optional    string    body    ASC: ascending order. DESC: descending order. Ensure that **field** is also set.
  --page
    optional    integer    body    Number of the page on which data is queried. By default, data on the first page is queried.
  --page_size
    optional    integer    body    Number of records returned on each page.
  --parameters
    optional    string    body    Parameters for querying spans.
  --real_source
    optional    string    body    URL that is actually invoked. This parameter exists when a root event exists.
  --real_source_full_match
    optional    boolean    body    Whether exact search is performed.
  --source
    optional    string    body    This parameter exists only when a root event exists.
  --source_full_match
    optional    boolean    body    Full match search.
  --span_id
    optional    string    body    ID of an RPC call. For a root span to be invoked, the value is 1. For the next spans to be invoked, the values are 1-1, 1-2, and so on.
  --start_time
    optional    integer    body    Start time.
  --start_time_string
    optional    string    body    Start time.
  --tags.{*}
    optional    string    body    Custom parameters, header or body parameters, httpMethod, bizCode, or parameters that may be added later.
  --tags_content
    optional    string    body    Search by the header, body, custom parameter, or other tag keywords.
  --time_used
    optional    integer    body    Time required.
  --time_used_max
    optional    integer    body    Maximum duration.
  --time_used_min
    optional    integer    body    Minimum duration.
  --trace_id
    optional    string    body    Global ID generated when the root span is invoked, which will be transparently transmitted during invocations.
  --type
    optional    string    body    Type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM ShowSpanSearch --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM ShowSpanSearch --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_id": 1,
    "biz_code": "value",
    "biz_id": 1,
    "class_name": "value",
    "code": 1,
    "codes": [
      {}
    ],
    "contain_tags_content": true,
    "domain_id": 1,
    "end_time_string": "value",
    "env_id": 1,
    "error_reasons": "value",
    "global_path": "value",
    "global_trace_id": "value",
    "has_error": true,
    "http_method": "value",
    "instance_id": 1,
    "is_async": true,
    "order_param": {
      "field": "value",
      "order": "value"
    },
    "page": 1,
    "page_size": 1,
    "parameters": "value",
    "real_source": "value",
    "real_source_full_match": true,
    "region": "value",
    "source": "value",
    "source_full_match": true,
    "span_id": "value",
    "start_time": 1,
    "start_time_string": "value",
    "tags": {
      "{*}": "value"
    },
    "tags_content": "value",
    "time_used": 1,
    "time_used_max": 1,
    "time_used_min": 1,
    "trace_id": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM ShowSpanSearch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "span_info_list": [
    {
      "app_id": 204292,
      "app_name": "lubanops-open-api",
      "app_type": "JAVA",
      "biz_id": 108903,
      "class_name": "org/apache/catalina/core/StandardHostValve",
      "code": 200,
      "domain_id": 2,
      "env_id": 194456,
      "env_name": "wulan",
      "global_trace_id": "421422-1745466413564-3952254",
      "has_error": false,
      "http_method": "GET",
      "instance_id": 421422,
      "instance_name": "apm2-lubanops-open-api-6689b46fdb-tkhhz(172.16.0.83)",
      "is_async": false,
      "log_group_id": "9902226b-1a7f-4709-9bdc-54d13f3d6757",
      "log_stream_id": "cc60abf5-abed-4cee-8cd2-f95c468dab3a",
      "print_trace_id_flag": true,
      "project_id": "fc6d40abe7e54492b7c7aa5a29d6cbab",
      "project_name": "cn-north-7",
      "real_source": "/apm2/health/v1/health-check",
      "region": "cn-north-7",
      "source": "/{{alphaNumeric}}/{{alphaNumeric}}/v1/health-check",
      "span_id": "1",
      "start_time": 1745466413564,
      "tags": {},
      "time_used": 0,
      "trace_id": "421422-1745466413564-3952254",
      "type": "Tomcat"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
