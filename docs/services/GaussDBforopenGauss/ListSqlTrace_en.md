# ListSqlTrace

This API is used to query full link information about a SQL statement execution (corresponding to the normalized SQL ID and unique SQL ID), including multidimensional time consumption statistics of each phase. For a distributed instance, you can query the full link of a SQL statement execution, including the time consumed by the SQL statement on both CNs and DNs.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/full-sql/sql-trace`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --sql_exec_id
    optional    string    query    **Definition**:
    Unique SQL ID, which corresponds to the kernel parameter debug_query_id. To obtain the value, see [Querying Full Data by SQL Statement](#EN-US_TOPIC_0000002452462436).
    **Constraints**:
    At least one of this parameter, sql_id, transaction_id, and trace_id (each serving as a filter) must be specified. Do not call this API without any filters.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --sql_id
    optional    string    query    **Definition**:
    Normalized SQL ID, which corresponds to the kernel parameter unique_sql_id. To obtain the value, see [Querying Full Data by SQL Statement](#EN-US_TOPIC_0000002452462436).
    **Constraints**:
    At least one of this parameter, sql_exec_id, transaction_id, and trace_id (each serving as a filter) must be specified. Do not call this API without any filters.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --trace_id
    optional    string    query    **Definition**:
    Link ID, which corresponds to the kernel field trace_id. To obtain the value, see [Querying Full Data by SQL Statement](#EN-US_TOPIC_0000002452462436).
    **Constraints**:
    At least one of this parameter, sql_id, sql_exec_id, and transaction_id (each serving as a filter) must be specified. Do not call this API without any filters.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --transaction_id
    optional    string    query    **Definition**:
    Transaction ID, which corresponds to the kernel parameter transaction_id. To obtain the value, see [Querying Full Data by SQL Statement](#EN-US_TOPIC_0000002452462436).
    **Constraints**:
    At least one of this parameter, sql_id, sql_exec_id, and trace_id (each serving as a filter) must be specified. Do not call this API without any filters.
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListSqlTrace --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListSqlTrace --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "sql_exec_id": "value",
    "sql_id": "value",
    "trace_id": "value",
    "transaction_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListSqlTrace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].component_id
    string    **Definition**:
    Component ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].node_id
    string    **Definition**:
    Node ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].transaction_id
    string    **Definition**:
    Transaction ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].sql_id
    string    **Definition**:
    Normalized SQL ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].sql_exec_id
    string    **Definition**:
    Unique SQL statement ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].db_name
    string    **Definition**:
    Database name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].schema_name
    string    **Definition**:
    Schema name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].start_time
    string    **Definition**:
    Statement start time, in the yyyy-mm-ddThh:mm: ssssssZ format. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].finish_time
    string    **Definition**:
    Statement end time, in the yyyy-mm-ddThh:mm: ssssssZ format. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].all_time
    integer    **Definition**:
    Total execution time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].user_name
    string    **Definition**:
    Username.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].client_addr
    string    **Definition**:
    IP address of the client that initiated the request.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].client_port
    integer    **Definition**:
    Port number of the client that initiated the request.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].trace_id
    string    **Definition**:
    Driver-specific trace ID, which is associated with an application request.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].application_name
    string    **Definition**:
    Name of the application that sends a request.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].session_id
    string    **Definition**:
    Session ID of a user.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].is_slow_sql
    boolean    **Definition**:
    Whether the SQL statement is slow.
    **Constraints**:
    N/A
    **Range**:
    true: The SQL statement is slow.  false: The SQL statement is not slow.
    **Default Value**:
    N/A
  [N].execution_time_details.resource_time.all_time
    integer    **Definition**:
    Total execution time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.resource_time.resource_time_details.cpu_time
    integer    **Definition**:
    CPU time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.resource_time.resource_time_details.data_io_time
    integer    **Definition**:
    I/O time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.resource_time.resource_time_details.other_time
    integer    **Definition**:
    Other execution time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.kernel_time.all_time
    integer    **Definition**:
    Total execution time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.kernel_time.kernel_time_details.parse_time
    integer    **Definition**:
    SQL parsing time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.kernel_time.kernel_time_details.rewrite_time
    integer    **Definition**:
    SQL rewriting time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.kernel_time.kernel_time_details.plan_time
    integer    **Definition**:
    SQL plan generation time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.kernel_time.kernel_time_details.execution_time
    integer    **Definition**:
    Execution time in the executor (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.kernel_time.kernel_time_details.other_time
    integer    **Definition**:
    Other execution time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.kernel_execution_time.all_time
    integer    **Definition**:
    Total execution time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.kernel_execution_time.kernel_execution_time_details.execution_time
    integer    **Definition**:
    Execution time in the executor (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.kernel_execution_time.kernel_execution_time_details.other_time
    integer    **Definition**:
    Other execution time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.code_wait_event_time.all_time
    integer    **Definition**:
    Total execution time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.code_wait_event_time.code_wait_event_time_details.events.[N].event_name
    string    **Definition**:
    Event name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.code_wait_event_time.code_wait_event_time_details.events.[N].event_time
    integer    **Definition**:
    Elapsed time for event processing (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.code_wait_event_time.code_wait_event_time_details.left_time
    integer    **Definition**:
    Elapsed time for other events (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.code_wait_event_time.code_wait_event_time_details.other_time
    integer    **Definition**:
    Other execution time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.resource_wait_event_time.all_time
    integer    **Definition**:
    Total execution time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.data_io_time.all_time
    integer    **Definition**:
    Total execution time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.data_io_time.data_io_time_details.events.[N].event_name
    string    **Definition**:
    Event name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.data_io_time.data_io_time_details.events.[N].event_time
    integer    **Definition**:
    Elapsed time for event processing (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.data_io_time.data_io_time_details.left_time
    integer    **Definition**:
    Elapsed time for other events (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.data_io_time.data_io_time_details.other_time
    integer    **Definition**:
    Other execution time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lock_time.all_time
    integer    **Definition**:
    Total execution time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lock_time.lock_time_details.events.[N].event_name
    string    **Definition**:
    Event name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lock_time.lock_time_details.events.[N].event_time
    integer    **Definition**:
    Elapsed time for event processing (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lock_time.lock_time_details.left_time
    integer    **Definition**:
    Elapsed time for other events (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lock_time.lock_time_details.other_time
    integer    **Definition**:
    Other execution time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lwlock_time.all_time
    integer    **Definition**:
    Total execution time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lwlock_time.lwlock_time_details.events.[N].event_name
    string    **Definition**:
    Event name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lwlock_time.lwlock_time_details.events.[N].event_time
    integer    **Definition**:
    Elapsed time for event processing (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lwlock_time.lwlock_time_details.left_time
    integer    **Definition**:
    Elapsed time for other events (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lwlock_time.lwlock_time_details.other_time
    integer    **Definition**:
    Other execution time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  [N].execution_time_details.wait_event_time.resource_wait_event_time.other_time
    integer    **Definition**:
    Other execution time (unit: μs).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "all_time": 146,
    "application_name": "app",
    "client_addr": "192.168.1.2",
    "client_port": 54890,
    "component_id": "dn_6001",
    "db_name": "postgres",
    "execution_time_details": {
      "kernel_execution_time": {
        "all_time": 146,
        "kernel_execution_time_details": {
          "execution_time": 10,
          "other_time": 136
        }
      },
      "kernel_time": {
        "all_time": 146,
        "kernel_time_details": {
          "execution_time": 10,
          "other_time": 140,
          "parse_time": 6,
          "plan_time": 0,
          "rewrite_time": 0
        }
      },
      "resource_time": {
        "all_time": 146,
        "resource_time_details": {
          "cpu_time": 115,
          "data_io_time": 0,
          "other_time": 31
        }
      },
      "wait_event_time": {
        "code_wait_event_time": {
          "all_time": 146,
          "code_wait_event_time_details": {
            "events": [
              {
                "event_name": "flush data",
                "event_time": 27
              },
              {
                "event_name": "wait xact commit command",
                "event_time": 10
              },
              {
                "event_name": "wait xact start command",
                "event_time": 3
              }
            ],
            "left_time": 0,
            "other_time": 106
          }
        },
        "resource_wait_event_time": {
          "all_time": 146,
          "other_time": 0,
          "resource_wait_event_time_details": {
            "data_io_time": {
              "all_time": 0,
              "data_io_time_details": {
                "events": [
                  {
                    "event_name": "BufHashTableSearch",
                    "event_time": 2
                  }
                ],
                "left_time": 0,
                "other_time": 0
              }
            },
            "lock_time": {
              "all_time": 0,
              "lock_time_details": {
                "events": [],
                "left_time": 0,
                "other_time": 0
              }
            },
            "lwlock_time": {
              "all_time": 0,
              "lwlock_time_details": {
                "events": [],
                "left_time": 0,
                "other_time": 0
              }
            }
          }
        }
      }
    },
    "finish_time": "2025-01-10 01:05:20 +0000",
    "node_id": "95a5d1d7442345c9bc977f253d88a9f4no14",
    "schema_name": "\\\"$user\\\",public",
    "session_id": "139654820001344",
    "sql_exec_id": "1945836514002115145",
    "sql_id": "1252930335",
    "start_time": "2025-01-10 01:05:20 +0000",
    "trace_id": "",
    "transaction_id": "0",
    "user_name": "root"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
