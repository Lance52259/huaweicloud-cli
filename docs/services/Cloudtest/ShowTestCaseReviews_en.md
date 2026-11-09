# ShowTestCaseReviews

Query review records based on test cases.

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /GT3KServer/v4/testcases/{{testcase_uri}}/review`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --testcase_uri
    required    string    path    Testcase URI
  --page_no
    required    integer    query    Page number
  --page_size
    required    integer    query    Page size
  --project_uuid
    required    string    query    Project id
  --version_uri
    required    string    query    Version URI
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ShowTestCaseReviews --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ShowTestCaseReviews --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "testcase_uri": "value"
  },
  "query": {
    "page_no": 1,
    "page_size": 1,
    "project_uuid": "value",
    "version_uri": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ShowTestCaseReviews --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    success|error
  result.total
    integer    If the number of start records is greater than the actual total number of records, the value is 0. This parameter is available only for pagination requests.
  result.value.[N].uri
    string    Review URI
  result.value.[N].testcase_name
    string    Testcase name
  result.value.[N].testcase_number
    string    Testcase number
  result.value.[N].testcase_stage
    string    Testcase stage
  result.value.[N].testcase_last_modified
    string    Testcase last modified
  result.value.[N].testcase_last_modified_timestamp
    integer    Testcase last modified timestamp
  result.value.[N].testcase_uri
    string    Testcase URI
  result.value.[N].version_uri
    string    Version URI
  result.value.[N].version_name
    string    Version name
  result.value.[N].comment
    string    Review comment
  result.value.[N].close_comment
    string    Review close comment
  result.value.[N].reviewer
    string    Reviewer
  result.value.[N].creation_date
    string    Creation date
  result.value.[N].creation_date_timestamp
    integer    Creation date timestamp
  result.value.[N].close_user_ids.[N].id
    string    ID
  result.value.[N].close_user_ids.[N].name
    string    Name
  result.value.[N].actual_close_person
    string    Actual closed-loop owner
  result.value.[N].status
    string    Review status
  result.value.[N].close_date
    string    Actual closed-loop time
  result.value.[N].close_date_timestamp
    integer    Review closed-loop timestamp
  result.value.[N].expect_close_date
    string    Expected Closure Time
  result.value.[N].expect_close_date_timestamp
    integer    Expected closed-loop timestamp
  result.reason
    string    Content of a service failure message
  result.page_size
    integer    Number of records displayed on each page
  result.page_no
    integer    -
  result.has_more
    boolean    Is there any more
  error.code
    string    Error code of a service failure.
  error.reason
    string    Business failure message
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "result": {
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": [
      {
        "actual_close_person": "z000001",
        "close_comment": "Pass",
        "close_date": "2022-10-31 00:00:00",
        "close_date_timestamp": 1660617231016,
        "close_user_ids": [
          "z000001",
          "z000002"
        ],
        "comment": "You are advised to change the case name.",
        "creation_date": "2022-10-31 00:00:00",
        "creation_date_timestamp": 1660617231016,
        "expect_close_date": "2022-10-31",
        "expect_close_date_timestamp": 1660617231016,
        "reviewer": "z000001",
        "status": "1",
        "testcase_last_modified": "2022-11-01 00:00:00",
        "testcase_last_modified_timestamp": 1660617231016,
        "testcase_name": "testcase1",
        "testcase_number": 1,
        "testcase_stage": "1",
        "testcase_uri": "63dasd3baf",
        "uri": "63dasd3bad",
        "version_name": "BaseLine",
        "version_uri": "63dasd3baf"
      }
    ]
  },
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
