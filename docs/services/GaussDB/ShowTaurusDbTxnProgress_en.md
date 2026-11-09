# ShowTaurusDbTxnProgress

This API is used to query the execution progress of transactions based on the transaction ID list. Currently, only the execution progress of rollback transactions can be queried.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/txn-progress`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    To obtain this value, see [Querying DB Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --node_id
    required    string    path    **Definition**
    
    Node ID.
    
    To obtain this value, see [Querying Details of a DB Instance](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlInstanceInfoUnifyStatus.html).
    
    **Constraints**
    
    The node role must be the primary node.
    
    **Range**
    
    The value contains 36 characters, starting with a UUID and ending with **no07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --action
    required    string    body    **Definition**
    Transaction action type.
    **Constraints**
    N/A
    **Range**
    **rollback**: transaction rollback progress query
    **Default Value**
    rollback
  --limit
    optional    integer    body    **Definition**
    
    Number of records returned by a query.
    
    **Constraints**
    
    The value must be a non-negative integer.
    
    **Range**
    
    1–100
    
    **Default Value**
    
    100
  --offset
    optional    integer    body    **Definition**
    
    Index offset. The query starts from the next piece of data indexed by this parameter.
    
    **Constraints**
    
    The value must be a non-negative integer.
    
    **Range**
    
    ≥ 0
    
    **Default Value**
    
    0
  --transaction_ids.[N]
    optional    array<string>    body    **Definition**
    List of unique transaction IDs.
    - If the list is empty or not passed, a full query will be performed, and information about all currently executing transactions will be returned based on the **limit** and **offset** pagination parameters.
    - If the list is not empty, exact matching will be performed and information about the transactions specified in **transaction_ids** will be returned. In this case, the pagination parameters (**limit** and **offset**) are invalid.
    **Constraints**
    A maximum of 100 transaction IDs can be queried at a time.
    **Range**
    List of character strings that comply with the transaction ID format
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowTaurusDbTxnProgress --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowTaurusDbTxnProgress --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "rollback",
    "limit": 0,
    "offset": 0,
    "transaction_ids": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowTaurusDbTxnProgress --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  transactions.[N].trx_id
    string    **Definition**
    Unique ID of a transaction.
    **Range**
    N/A
  transactions.[N].estimated_remaining_time
    integer    **Definition**
    Estimated remaining time for completion, in seconds.
    **Range**
    > 0
  transactions.[N].trx_mysql_thread_id
    integer    **Definition**
    ID of a user session thread.
    **Range**
    N/A
  transactions.[N].trx_query
    string    **Definition**
    Additional information, which is usually the statement that is being executed.
    **Range**
    N/A
  transactions.[N].trx_started
    string    **Definition**
    Transaction start time.
    **Range**
    N/A
  transactions.[N].trx_rows_modified
    integer    **Definition**
    Number of rows modified by the transaction.
    **Range**
    ≥ 0
  total_count
    integer    **Definition**
    Total number of transaction records that meet the search criteria.
    **Range**
    0–100
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 2,
  "transactions": [
    {
      "estimated_remaining_time": 120,
      "trx_id": "txn1",
      "trx_mysql_thread_id": 2075425,
      "trx_query": "select sleep(1000)",
      "trx_rows_modified": 0,
      "trx_started": "2026-04-30T18:00:00Z"
    },
    {
      "estimated_remaining_time": 0,
      "trx_id": "txn2",
      "trx_mysql_thread_id": 2075426,
      "trx_query": "show processlist",
      "trx_rows_modified": 0,
      "trx_started": "2026-04-30T18:05:00Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
