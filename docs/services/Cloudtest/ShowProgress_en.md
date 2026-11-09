# ShowProgress

Obtaining the progress of an asynchronous task

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /GT3KServer/v4/progress/{{operation_uri}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --operation_uri
    required    string    path    Asynchronous task uri
  --project_uuid
    optional    string    query    Project UUID
```

## Examples

```bash
hcloud Cloudtest ShowProgress --cli-profile=profileName --operation_uri=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    External, success|error; internal, ok|failed
  result.total
    integer    If the number of start records is greater than the actual total number of records, the value is 0. This parameter is available only for pagination requests.
  result.value.uri
    string    Asynchronous task uri
  result.value.name
    string    Asynchronous Progress Name
  result.value.total
    integer    Total number of resources
  result.value.completed
    boolean    Whether the asynchronous task is complete
  result.value.cancelled
    boolean    Whether the asynchronous task is cancel
  result.value.informations.[N]
    array<string>    Prompt message list
  result.value.code
    string    Error Code
  result.value.reason
    string    Error information
  result.value.submitted_time
    string    Submitted time
  result.value.begin_time
    string    Start Time
  result.value.end_time
    string    End Time
  result.value.server_ip
    string    Service ip
  result.value.last_modified_time
    integer    Last Modification Time
  result.value.finished_count
    integer    Total Number of Completed Executions
  result.value.return_value
    object    Return value of an asynchronous task
  result.value.exception_message
    string    Exception Information
  result.value.line_up_num
    integer    lin number
  result.value.asyn_operation_key
    string    Key of an asynchronous task.
  result.value.is_ended
    boolean    Ended or not
  result.value.finished_percent
    integer    Asynchronous operation completion progress
  result.reason
    string    Content of a service failure message. This parameter is available only for internal interfaces.
  result.page_size
    integer    -
  result.page_no
    integer    -
  result.has_more
    boolean    -
  error.code
    string    Error code of a service failure.
  error.reason
    string    Business failure message
  request_id
    string    The value is transferred by the interface invoking party. You are advised to use the UUID to ensure the uniqueness of the request.
  server_address
    string    This attribute is available only for internal interfaces.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": {
      "asyn_operation_key": "efdb403066474ab08836b9eeaaa23bcanull",
      "begin_time": "2020-10-29 16:33:40",
      "cancelled": false,
      "code": "Only external interfaces return this content.",
      "completed": false,
      "end_time": "2020-11-29 16:33:40",
      "exception_message": "import resource error",
      "finished_count": 100,
      "finished_percent": 90,
      "informations": "[\"import resource error\"]",
      "is_ended": true,
      "last_modified_time": 12345678911,
      "line_up_num": 5,
      "name": "Introduce test cases.",
      "reason": "Content of the message indicating that the service fails",
      "return_value": "{\"caseUris\":[\"004t0evbbmc1\",\"002svqnakhj\",\"002t7hmskb3\"],\"updateCount\":3,\"createCount\":0,\"ignoreCount\":0}",
      "server_ip": "XX.XX.XX.XX",
      "submitted_time": "2020-08-29 16:33:40",
      "total": 100,
      "uri": "fasd2fasew2"
    }
  },
  "server_address": "string",
  "status": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "code": "string",
  "reason": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
