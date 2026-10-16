# ShowAnalysisSessionResult

Query session analysis results

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/session-analysis-result`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --node_id
    required    string    path    Node ID
  --job_id
    required    string    query    Job ID
```

## Examples

```bash
hcloud DAS ShowAnalysisSessionResult --cli-profile=profileName --project_id=value --instance_id=value --node_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].total_count
    integer    Total number of analyzed sessions
  [N].top_state_duration.[N].session_id
    string    Session ID
  [N].top_state_duration.[N].user
    string    Username
  [N].top_state_duration.[N].host
    string    Host IP
  [N].top_state_duration.[N].database_name
    string    Database name
  [N].top_state_duration.[N].execution_status
    string    Execution status
  [N].top_state_duration.[N].command
    string    Command type
  [N].top_state_duration.[N].sql_statement
    string    SQL statement
  [N].top_state_duration.[N].state_duration
    string    State duration (seconds)
  [N].top_state_duration.[N].transaction_duration
    string    Transaction duration (seconds)
  [N].top_state_duration.[N].transaction_id
    string    Transaction ID
  [N].top_state_duration.[N].transaction_lock_wait_time
    string    Transaction lock wait time (seconds)
  [N].top_state_duration.[N].transaction_status
    string    Transaction status
  [N].top_state_duration.[N].rows_locked_by_transactions
    string    Rows locked by transactions
  [N].top_state_duration.[N].tables_locked_by_transactions
    string    Tables locked by transactions
  [N].top_state_duration.[N].rows_updated_by_transactions
    string    Rows updated by transactions
  [N].top_transaction_duration.[N].session_id
    string    Session ID
  [N].top_transaction_duration.[N].user
    string    Username
  [N].top_transaction_duration.[N].host
    string    Host IP
  [N].top_transaction_duration.[N].database_name
    string    Database name
  [N].top_transaction_duration.[N].execution_status
    string    Execution status
  [N].top_transaction_duration.[N].command
    string    Command type
  [N].top_transaction_duration.[N].sql_statement
    string    SQL statement
  [N].top_transaction_duration.[N].state_duration
    string    State duration (seconds)
  [N].top_transaction_duration.[N].transaction_duration
    string    Transaction duration (seconds)
  [N].top_transaction_duration.[N].transaction_id
    string    Transaction ID
  [N].top_transaction_duration.[N].transaction_lock_wait_time
    string    Transaction lock wait time (seconds)
  [N].top_transaction_duration.[N].transaction_status
    string    Transaction status
  [N].top_transaction_duration.[N].rows_locked_by_transactions
    string    Rows locked by transactions
  [N].top_transaction_duration.[N].tables_locked_by_transactions
    string    Tables locked by transactions
  [N].top_transaction_duration.[N].rows_updated_by_transactions
    string    Rows updated by transactions
  [N].sql_templates.[N].sql_template
    string    SQL template
  [N].sql_templates.[N].database_name
    string    Database name
  [N].sql_templates.[N].total_count
    integer    Total execution count
  [N].sql_templates.[N].avg_execute_time
    number    Average execution time (seconds)
  [N].sql_templates.[N].total_execute_time
    number    Total execution time (seconds)
  [N].sql_templates.[N].top_state_duration_list.[N].session_id
    string    Session ID
  [N].sql_templates.[N].top_state_duration_list.[N].user
    string    Username
  [N].sql_templates.[N].top_state_duration_list.[N].host
    string    Host IP
  [N].sql_templates.[N].top_state_duration_list.[N].database_name
    string    Database name
  [N].sql_templates.[N].top_state_duration_list.[N].execution_status
    string    Execution status
  [N].sql_templates.[N].top_state_duration_list.[N].command
    string    Command type
  [N].sql_templates.[N].top_state_duration_list.[N].sql_statement
    string    SQL statement
  [N].sql_templates.[N].top_state_duration_list.[N].state_duration
    string    State duration (seconds)
  [N].sql_templates.[N].top_state_duration_list.[N].transaction_duration
    string    Transaction duration (seconds)
  [N].sql_templates.[N].top_state_duration_list.[N].transaction_id
    string    Transaction ID
  [N].sql_templates.[N].top_state_duration_list.[N].transaction_lock_wait_time
    string    Transaction lock wait time (seconds)
  [N].sql_templates.[N].top_state_duration_list.[N].transaction_status
    string    Transaction status
  [N].sql_templates.[N].top_state_duration_list.[N].rows_locked_by_transactions
    string    Rows locked by transactions
  [N].sql_templates.[N].top_state_duration_list.[N].tables_locked_by_transactions
    string    Tables locked by transactions
  [N].sql_templates.[N].top_state_duration_list.[N].rows_updated_by_transactions
    string    Rows updated by transactions
  [N].sql_templates.[N].top_transaction_duration_list.[N].session_id
    string    Session ID
  [N].sql_templates.[N].top_transaction_duration_list.[N].user
    string    Username
  [N].sql_templates.[N].top_transaction_duration_list.[N].host
    string    Host IP
  [N].sql_templates.[N].top_transaction_duration_list.[N].database_name
    string    Database name
  [N].sql_templates.[N].top_transaction_duration_list.[N].execution_status
    string    Execution status
  [N].sql_templates.[N].top_transaction_duration_list.[N].command
    string    Command type
  [N].sql_templates.[N].top_transaction_duration_list.[N].sql_statement
    string    SQL statement
  [N].sql_templates.[N].top_transaction_duration_list.[N].state_duration
    string    State duration (seconds)
  [N].sql_templates.[N].top_transaction_duration_list.[N].transaction_duration
    string    Transaction duration (seconds)
  [N].sql_templates.[N].top_transaction_duration_list.[N].transaction_id
    string    Transaction ID
  [N].sql_templates.[N].top_transaction_duration_list.[N].transaction_lock_wait_time
    string    Transaction lock wait time (seconds)
  [N].sql_templates.[N].top_transaction_duration_list.[N].transaction_status
    string    Transaction status
  [N].sql_templates.[N].top_transaction_duration_list.[N].rows_locked_by_transactions
    string    Rows locked by transactions
  [N].sql_templates.[N].top_transaction_duration_list.[N].tables_locked_by_transactions
    string    Tables locked by transactions
  [N].sql_templates.[N].top_transaction_duration_list.[N].rows_updated_by_transactions
    string    Rows updated by transactions
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "sql_templates": [
      "string"
    ],
    "top_state_duration": [
      "string"
    ],
    "top_transaction_duration": [
      "string"
    ],
    "total_count": 1250
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
