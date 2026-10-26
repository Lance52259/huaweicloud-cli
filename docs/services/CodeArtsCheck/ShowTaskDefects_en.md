# ShowTaskDefects

This API is used to query defect result details by check task ID in pagination mode.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `GET /v2/tasks/{{task_id}}/defects-detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --task_id
    required    string    path    Task ID.
  --limit
    optional    integer    query    Number of records displayed on each page. A maximum of 100 records can be displayed on each page.
  --offset
    optional    integer    query    Pagination index, offset
  --severity
    optional    string    query    Indicates the severity. 0: critical; 1: major; 2: minor; 3: warning.
  --status_ids
    optional    string    query    Filter by Issue Status
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsCheck ShowTaskDefects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsCheck ShowTaskDefects --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "task_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "severity": "value",
    "status_ids": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsCheck ShowTaskDefects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  defects.[N].defect_id
    string    ID of a defect.
  defects.[N].defect_checker_name
    string    Name of the check item corresponding to the defect
  defects.[N].defect_status
    string    Defect status. The options are as follows: 0: resolved; 1: resolved; 2: ignored.
  defects.[N].rule_system_tags
    string    Rule tag. Multiple tags are separated by commas (,).
  defects.[N].rule_name
    string    NATRuleName
  defects.[N].line_number
    string    Line No. of the File Where the Defect Is Located
  defects.[N].defect_content
    string    Defect Description
  defects.[N].defect_level
    string    Defect level. The options are as follows: 0: critical; 1: major; 2: minor; 3: warning.
  defects.[N].file_path
    string    Defect File Path
  defects.[N].created_at
    string    Creation Time
  defects.[N].issue_key
    string    Unique ID of a question.
  defects.[N].fragment.[N].line_num
    string    Line number
  defects.[N].fragment.[N].line_content
    string    Content of the Code Line
  defects.[N].fragment.[N].start_offset
    integer    Defect Start Column No.
  defects.[N].fragment.[N].end_offset
    integer    Defect End Column No.
  defects.[N].events.[N].description
    string    description
  defects.[N].events.[N].fix_suggestions.[N]
    array<string>    fix suggestions
  defects.[N].events.[N].line
    integer    The line where the defect is located
  defects.[N].events.[N].end_line
    integer    The line where the defect ends
  defects.[N].events.[N].code_context_start_line
    integer    The line where the defect starts
  defects.[N].events.[N].main
    boolean    Code segment
  defects.[N].events.[N].path
    string    file path
  defects.[N].events.[N].tag
    string    label
  defects.[N].events.[N].main_buggy_code
    string    main buggy code
  defects.[N].events.[N].code_context
    string    code context
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "defects": [
    {
      "created_at": "2020-07-21T02:12:01Z",
      "defect_checker_name": "Disallow fallthrough of `case` statements",
      "defect_content": "Update or refactor this function so that its implementation doesn't duplicate the one on line 60.",
      "defect_id": "5b71a4594bcb4a69a33f576c3564e6cc",
      "defect_level": "1",
      "defect_status": "0",
      "file_path": "code/types/functions.ts",
      "fragment": [
        {
          "end_offset": -1,
          "line_content": "    export function padding(all: number);",
          "line_num": "78",
          "start_offset": -1
        },
        {
          "end_offset": -1,
          "line_content": "    export function padding(topAndBottom: number, leftAndRight: number);",
          "line_num": "79",
          "start_offset": -1
        },
        {
          "end_offset": -1,
          "line_content": "    export function padding(top: number, right: number, bottom: number, left: number);",
          "line_num": "80",
          "start_offset": -1
        },
        {
          "end_offset": 19,
          "line_content": "    export function padding(a: number, b?: number, c?: number, d?: number) {",
          "line_num": "81",
          "start_offset": 11
        },
        {
          "end_offset": -1,
          "line_content": "        if (b === undefined \u0026\u0026 c === undefined \u0026\u0026 d === undefined) {",
          "line_num": "82",
          "start_offset": -1
        }
      ],
      "issue_key": "AA76E96XXXXXXXXXXXXXXXXXCAAE5",
      "line_number": "81",
      "rule_name": "FossScan.1 OpenSource Software",
      "rule_system_tags": "fossscan"
    },
    {
      "created_at": "2020-07-21T02:12:01Z",
      "defect_checker_name": "Disallow fallthrough of `case` statements",
      "defect_content": "Update or refactor this function so that its implementation doesn't duplicate the one on line 173.",
      "defect_id": "5b71a4594wtrfsgrew546t466c3564e6cc",
      "defect_level": "1",
      "defect_status": "0",
      "file_path": "code/types/types.ts",
      "fragment": [
        {
          "end_offset": -1,
          "line_content": "    var _value;",
          "line_num": "187",
          "start_offset": -1
        },
        {
          "end_offset": -1,
          "line_content": "    function getOrSet(): number;",
          "line_num": "188",
          "start_offset": -1
        },
        {
          "end_offset": -1,
          "line_content": "    function getOrSet(value: number);",
          "line_num": "189",
          "start_offset": -1
        },
        {
          "endOffset": 12,
          "line_content": " \"    function getOrSet(value?: number) {\"",
          "line_num": "190",
          "startOffset": 4
        },
        {
          "end_offset": -1,
          "line_content": " \"        if (value === undefined) {\"",
          "line_num": "191",
          "start_offset": -1
        }
      ],
      "issue_key": "AA76E96XXXXXXXXXXXXXXXXXFE3B6",
      "line_number": "190",
      "rule_name": "FossScan.1 OpenSource Software",
      "rule_system_tags": "fossscan"
    }
  ],
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CC.00000000",
  "error_msg": "The network is busy. Please try again later."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CC.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
