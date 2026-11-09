# ListCompareResult

This API is used to query the comparison result.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/query-compare-result`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --current_page
    required    integer    body    Current page number for pagination query, which is valid for the query result of comparison tasks.
  --job_id
    required    string    body    Task ID.
  --per_page
    required    integer    body    Number of records on each page. This parameter is valid only for query results of comparison tasks.
  --content_compare_id
    optional    string    body    ID of the value comparison task that requests the query result.
  --line_compare_id
    optional    string    body    ID of the row comparison task that requests the query result.
  --object_level_compare_id
    optional    string    body    ID of the object-level comparison task that requests the query result.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ListCompareResult/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListCompareResult/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "content_compare_id": "string",
    "current_page": 1,
    "job_id": "string",
    "line_compare_id": "string",
    "object_level_compare_id": "string",
    "per_page": 2
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ListCompareResult/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
  object_level_compare_results.compare_task_id
    string    ID of an object-level comparison task.
  object_level_compare_results.object_compare_overview.[N].object_type
    string    Object type.
    - DB-Database
    - TABLE: table
    - VIEW - View
    - EVENT: event
    - ROUTINE - Stored Procedures and Functions
    - INDEX: index; TRIGGER: trigger
    - SYNONYM - Synonyms
    - FUNCTION - Function
    - PROCEDURE: stored procedure
    - TYPE: user-defined type
    - RULE: rule
    - DEFAULT_TYPE: default value
    - PLAN_GUIDE: execution plan
    - CONSTRAINT - Constraint
    - FILE_GROUP: file group
    - PARTITION_FUNCTION: partition function
    - PARTITION_SCHEME - Partition Scheme
    - TABLE_COLLATION: sorting rule of a table
  object_level_compare_results.object_compare_overview.[N].object_compare_result
    string    Comparison result.
    - CONSISTENT - Consistent
    - INCONSISTENT: inconsistent
    - COMPARING - Comparing
    - WAITING_FOR_COMPARISON: waiting for comparison
    - FAILED_TO_COMPARE: The comparison fails.
    - TARGET_DB_NOT_EXIT-The destination database does not exist.
    - CAN_NOT_COMPARE - Cannot compare
  object_level_compare_results.object_compare_overview.[N].target_count
    integer    Number of objects of this type in the destination database.
  object_level_compare_results.object_compare_overview.[N].source_count
    integer    Number of objects of this type in the source database.
  object_level_compare_results.object_compare_overview.[N].diff_count
    integer    Number of differences between the source and destination databases.
  object_level_compare_results.object_compare_details.{*}.[N].source_db_name
    string    Source database name.
  object_level_compare_results.object_compare_details.{*}.[N].target_db_name
    string    Destination database name.
  object_level_compare_results.object_compare_details.{*}.[N].source_db_value
    string    Value in the source database.
  object_level_compare_results.object_compare_details.{*}.[N].target_db_value
    string    Value in the destination database.
  object_level_compare_results.object_compare_details.{*}.[N].error_message
    string    Error message.
  object_level_compare_results.error_code
    string    Error code.
  object_level_compare_results.error_msg
    string    Error message.
  line_compare_results.compare_task_id
    string    ID of a row comparison task.
  line_compare_results.line_compare_overview.[N].source_db_name
    string    Source database name.
  line_compare_results.line_compare_overview.[N].target_db_name
    string    Destination database name.
  line_compare_results.line_compare_overview.[N].line_compare_result
    string    Comparison result.
    - CONSISTENT - Consistent
    - INCONSISTENT: inconsistent
    - COMPARING - Comparing
    - WAITING_FOR_COMPARISON: waiting for comparison
    - FAILED_TO_COMPARE: The comparison fails.
    - TARGET_DB_NOT_EXIT-The destination database does not exist.
    - CAN_NOT_COMPARE - Cannot compare
  line_compare_results.line_compare_overview_count
    integer    Row comparison result overview.
  line_compare_results.line_compare_details.[N].source_db_name
    string    Source database name.
  line_compare_results.line_compare_details.[N].line_compare_detail.[N].source_table_name
    string    Table name of the source database.
  line_compare_results.line_compare_details.[N].line_compare_detail.[N].target_table_name
    string    Table name of the destination database.
  line_compare_results.line_compare_details.[N].line_compare_detail.[N].source_row_num
    integer    Number of table rows in the source database.
  line_compare_results.line_compare_details.[N].line_compare_detail.[N].target_row_num
    integer    Number of table rows in the destination database.
  line_compare_results.line_compare_details.[N].line_compare_detail.[N].diff_row_num
    integer    Difference between the tables in the source and destination databases.
  line_compare_results.line_compare_details.[N].line_compare_detail.[N].line_compare_result
    string    Comparison result.
    - CONSISTENT - Consistent
    - INCONSISTENT: inconsistent
    - COMPARING - Comparing
    - WAITING_FOR_COMPARISON: waiting for comparison
    - FAILED_TO_COMPARE: The comparison fails.
    - TARGET_DB_NOT_EXIT-The destination database does not exist.
    - CAN_NOT_COMPARE - Cannot compare
  line_compare_results.line_compare_details.[N].line_compare_detail.[N].message
    string    Additional information.
  line_compare_results.line_compare_details.[N].line_compare_detail_count
    integer    Total number of row comparison results in the database.
  line_compare_results.error_code
    string    Error code.
  line_compare_results.error_msg
    string    Error message.
  content_compare_results.compare_task_id
    string    ID of a value comparison task.
  content_compare_results.content_compare_overview.[N].source_db_name
    string    Source database name.
  content_compare_results.content_compare_overview.[N].target_db_name
    string    Destination database name.
  content_compare_results.content_compare_overview.[N].content_compare_result
    string    Comparison result.
    - CONSISTENT - Consistent
    - INCONSISTENT: inconsistent
    - COMPARING - Comparing
    - WAITING_FOR_COMPARISON: waiting for comparison
    - FAILED_TO_COMPARE: The comparison fails.
    - TARGET_DB_NOT_EXIT-The destination database does not exist.
    - CAN_NOT_COMPARE - Cannot compare
  content_compare_results.content_compare_overview_count
    integer    Total number of value comparison results.
  content_compare_results.content_compare_details.[N].source_db_name
    string    Source database name.
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].source_db_name
    string    Source database name.
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].target_db_name
    string    Destination database name.
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].source_table_name
    string    Table name of the source database.
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].target_table_name
    string    Table name of the destination database.
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].source_row_num
    integer    Number of rows in the table of the source database.
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].target_row_num
    integer    Number of rows in the table of the destination database.
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].diff_row_num
    integer    Difference between the tables in the source and destination databases.
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].line_compare_result
    string    Row comparison result.
    - CONSISTENT - Consistent
    - INCONSISTENT: inconsistent
    - COMPARING - Comparing
    - WAITING_FOR_COMPARISON: waiting for comparison
    - FAILED_TO_COMPARE: The comparison fails.
    - TARGET_DB_NOT_EXIT-The destination database does not exist.
    - CAN_NOT_COMPARE - Cannot compare
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].content_compare_result
    string    Value comparison result.
    - CONSISTENT - Consistent
    - INCONSISTENT: inconsistent
    - COMPARING - Comparing
    - WAITING_FOR_COMPARISON: waiting for comparison
    - FAILED_TO_COMPARE: The comparison fails.
    - TARGET_DB_NOT_EXIT-The destination database does not exist.
    - CAN_NOT_COMPARE - Cannot compare
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].message
    string    Additional information.
  content_compare_results.content_compare_details.[N].content_compare_detail_count
    integer    Total number of value comparison results.
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].source_db_name
    string    Source database name.
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].target_db_name
    string    Destination database name.
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].source_table_name
    string    Table name of the source database.
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].target_table_name
    string    Table name of the destination database.
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].source_row_num
    integer    Number of rows in the table of the source database.
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].target_row_num
    integer    Number of rows in the table of the destination database.
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].diff_row_num
    integer    Difference between the tables in the source and destination databases.
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].line_compare_result
    string    Row comparison result.
    - CONSISTENT - Consistent
    - INCONSISTENT: inconsistent
    - COMPARING - Comparing
    - WAITING_FOR_COMPARISON: waiting for comparison
    - FAILED_TO_COMPARE: The comparison fails.
    - TARGET_DB_NOT_EXIT-The destination database does not exist.
    - CAN_NOT_COMPARE - Cannot compare
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].content_compare_result
    string    Value comparison result.
    - CONSISTENT - Consistent
    - INCONSISTENT: inconsistent
    - COMPARING - Comparing
    - WAITING_FOR_COMPARISON: waiting for comparison
    - FAILED_TO_COMPARE: The comparison fails.
    - TARGET_DB_NOT_EXIT-The destination database does not exist.
    - CAN_NOT_COMPARE - Cannot compare
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].message
    string    Additional information.
  content_compare_results.content_compare_details.[N].content_uncompare_detail_count
    integer    Total number of value comparison results (tables that cannot be compared).
  content_compare_results.content_compare_diffs.[N].source_db_name
    string    Source database name.
  content_compare_results.content_compare_diffs.[N].source_table_name
    string    Table name of the source database.
  content_compare_results.content_compare_diffs.[N].content_compare_diff.[N].target_select_sql
    string    Query the SQL statements of the destination database.
  content_compare_results.content_compare_diffs.[N].content_compare_diff.[N].source_select_sql
    string    Query the SQL statements of the source database.
  content_compare_results.content_compare_diffs.[N].content_compare_diff.[N].source_key_value.[N]
    array<string>    Key value list of the source database.
  content_compare_results.content_compare_diffs.[N].content_compare_diff.[N].target_key_value.[N]
    array<string>    Key value list of the destination database.
  content_compare_results.content_compare_diffs.[N].content_compare_diff_count
    integer    Total number of differences in the value comparison result.
  content_compare_results.error_code
    string    Error code
  content_compare_results.error_msg
    string    Error message.
  compare_task_list_results.compare_task_list.[N].compare_task_id
    string    ID of a comparison task.
  compare_task_list_results.compare_task_list.[N].compare_type
    string    Type of a comparison task.
    **lines**: row comparison; **contents**: value comparison; **object_comparison**: object-level comparison and storage; **object**: object-level comparison and storage; **account**: account comparison; **random**: sampling comparison; **node**: kernel calculation comparison result; **mgr**: management calculation comparison result
  compare_task_list_results.compare_task_list.[N].compare_task_status
    string    Status of a comparison task.
    - RUNNING: running
    - WAITING_FOR_RUNNING: waiting to be started
    - SUCCESSFUL: completed
    - FAILED: failure
    - CANCELLED: canceled
    - TIMEOUT_INTERRUPT: timeout interrupt
    - FULL_DOING: full verification in progress
    - INCRE_DOING: incremental verification in progress
  compare_task_list_results.compare_task_list.[N].create_time
    string    Comparison start time
  compare_task_list_results.compare_task_list.[N].end_time
    string    Comparison end time
  compare_task_list_results.compare_task_list_count
    integer    Total number of comparison tasks.
  compare_task_list_results.error_msg
    string    Error message.
  compare_task_list_results.error_code
    string    Error code
  error_code
    string    Error code.
  error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "compare_task_list_results": {
    "compare_task_list": [
      {
        "compare_task_id": "08cad1f8-9de2-42fa-b8ce-6c36daf730f6",
        "compare_task_status": "SUCCESSFUL",
        "compare_type": "contents",
        "create_time": "1607766111833",
        "end_time": "1607766310812"
      },
      {
        "compare_task_id": "dc1683d9-bdf2-4be9-967f-6ef0953369bc",
        "compare_task_status": "SUCCESSFUL",
        "compare_type": "object_comparison",
        "create_time": "1607766110535",
        "end_time": "1607766127373"
      }
    ],
    "compare_task_list_count": 8
  },
  "content_compare_results": {
    "compare_task_id": "79e206e6-13eb-4556-8cd5-c994c9cbd4e6",
    "content_compare_details": [
      {
        "content_compare_detail": [
          {
            "content_compare_result": "INCONSISTENT",
            "diff_row_num": 1,
            "line_compare_result": "INCONSISTENT",
            "source_db_name": "may_5",
            "source_row_num": 0,
            "source_table_name": "table_name_0",
            "target_db_name": "may_5",
            "target_row_num": 1,
            "target_table_name": "table_name_0"
          },
          {
            "content_compare_result": "CONSISTENT",
            "diff_row_num": 0,
            "line_compare_result": "CONSISTENT",
            "source_db_name": "may_5",
            "source_row_num": 0,
            "source_table_name": "table_name_1",
            "target_db_name": "may_5",
            "target_row_num": 0,
            "target_table_name": "table_name_1"
          }
        ],
        "content_compare_detail_count": 2,
        "content_uncompare_detail": [],
        "content_uncompare_detail_count": 0,
        "source_db_name": "may_5"
      }
    ],
    "content_compare_diffs": [
      {
        "content_compare_diff": [
          {
            "target_key_value": [
              "5"
            ],
            "target_select_sql": "select * from may_5.table_name_0 where id = 5"
          }
        ],
        "content_compare_diff_count": 1,
        "source_db_name": "may_5",
        "source_table_name": "table_name_0"
      }
    ],
    "content_compare_overview": [
      {
        "content_compare_result": "INCONSISTENT",
        "source_db_name": "may_5",
        "target_db_name": "may_5"
      }
    ],
    "content_compare_overview_count": 1
  },
  "job_id": "c6e65e6a-de99-4112-9697-7c1923ajb201",
  "line_compare_results": {
    "compare_task_id": "d45d569d-0a80-4cef-a412-da2a3bcdc9b7",
    "line_compare_details": [
      {
        "line_compare_detail": [
          {
            "diff_row_num": 1,
            "line_compare_result": "INCONSISTENT",
            "source_row_num": 0,
            "source_table_name": "table_name_0",
            "target_row_num": 1,
            "target_table_name": "table_name_0"
          },
          {
            "diff_row_num": 0,
            "line_compare_result": "CONSISTENT",
            "source_row_num": 0,
            "source_table_name": "table_name_1",
            "target_row_num": 0,
            "target_table_name": "table_name_1"
          }
        ],
        "line_compare_detail_count": 2,
        "source_db_name": "may_5"
      }
    ],
    "line_compare_overview": [
      {
        "line_compare_result": "INCONSISTENT",
        "source_db_name": "may_5",
        "target_db_name": "may_5"
      }
    ],
    "line_compare_overview_count": 1
  },
  "object_level_compare_results": {
    "compare_task_id": "dc1683d9-bdf2-4be9-967f-6ef0953369bc",
    "object_compare_details": {
      "DB": [
        {
          "source_db_name": "may_5",
          "source_db_value": "may_5",
          "target_db_name": "may_5",
          "target_db_value": "may_5"
        }
      ],
      "INDEX": [
        {
          "source_db_name": "may_5",
          "source_db_value": "`add_table_name_0`.`PRIMARY`",
          "target_db_name": "may_5",
          "target_db_value": "`add_table_name_0`.`PRIMARY`"
        },
        {
          "source_db_name": "may_5",
          "source_db_value": "`add_table_name_0`.`bak0`",
          "target_db_name": "may_5",
          "target_db_value": "`add_table_name_0`.`bak0`"
        }
      ],
      "TABLE": [
        {
          "source_db_name": "may_5",
          "source_db_value": "add_table_name_0",
          "target_db_name": "may_5",
          "target_db_value": "add_table_name_0"
        },
        {
          "source_db_name": "may_5",
          "source_db_value": "table_name_3",
          "target_db_name": "may_5",
          "target_db_value": "table_name_3"
        }
      ]
    },
    "object_compare_overview": [
      {
        "diff_count": 0,
        "object_compare_result": "CONSISTENT",
        "object_type": "DB",
        "source_count": 1,
        "target_count": 1
      },
      {
        "diff_count": 0,
        "object_compare_result": "CONSISTENT",
        "object_type": "INDEX",
        "source_count": 12,
        "target_count": 12
      },
      {
        "diff_count": 0,
        "object_compare_result": "CONSISTENT",
        "object_type": "TABLE",
        "source_count": 6,
        "target_count": 6
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
