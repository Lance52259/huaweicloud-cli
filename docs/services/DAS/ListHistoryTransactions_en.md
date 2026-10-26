# ListHistoryTransactions

get historical transaction list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/transaction/{{instance_id}}/get-history-transaction-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --end_at
    required    integer    query    collection end time (Unix timestamp, milliseconds)
  --start_at
    required    integer    query    collection start time (Unix timestamp, milliseconds)
  --last_sec_max
    optional    integer    query    duration upper limit
  --last_sec_min
    optional    integer    query    duration lower limit
  --order
    optional    string    query    Sort field
  --order_by
    optional    string    query    Ascending|Descending
  --page_num
    optional    integer    query    page number
  --page_size
    optional    integer    query    page size
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListHistoryTransactions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListHistoryTransactions --skeleton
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
    "end_at": 1,
    "last_sec_max": 1,
    "last_sec_min": 1,
    "order": "value",
    "order_by": "value",
    "page_num": 1,
    "page_size": 1,
    "start_at": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListHistoryTransactions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total historical transactions
  transaction_info_list.[N].last_sec
    integer    transaction duration
  transaction_info_list.[N].wait_locks
    integer    lock wait count
  transaction_info_list.[N].hold_locks
    integer    lock hold count
  transaction_info_list.[N].occurrence_time
    integer    occurrence time
  transaction_info_list.[N].detail
    string    transaction content
  transaction_info_list.[N].collect_time
    integer    collection time
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
