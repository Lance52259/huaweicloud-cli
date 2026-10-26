# ListTransactions

Querying the Historical Transaction List.
Currently, only MySQL DB instances are supported. Only historical transactions of the last seven days can be viewed..

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/transaction`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type
  --instance_id
    required    string    path    Instance ID
  --datastore_type
    required    string    query    Database type. MySQL is supported.
  --end_at
    required    integer    query    End time, which is in the format of unix_timestamp. The unit is millisecond.
  --start_at
    required    integer    query    Start time, which is in the format of unix_timestamp. The unit is millisecond.
  --last_sec_max
    optional    integer    query    Maximum Duration
  --last_sec_min
    optional    integer    query    Minimum Duration
  --order
    optional    string    query    sort field
  --order_by
    optional    string    query    Sorting order(asc|desc)
  --page_num
    optional    integer    query    page num
  --page_size
    optional    integer    query    page size
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListTransactions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListTransactions --skeleton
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
    "datastore_type": "value",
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
hcloud DAS ListTransactions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of historical transactions
  transaction_info_list.[N].last_sec
    integer    Transaction Duration
  transaction_info_list.[N].wait_locks
    integer    Number of waiting locks
  transaction_info_list.[N].hold_locks
    integer    Number of Locks Held
  transaction_info_list.[N].occurrence_time
    integer    Occurrence time
  transaction_info_list.[N].detail
    string    Transaction detail
  transaction_info_list.[N].collect_time
    integer    collect time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 1,
  "transaction_info_list": [
    {
      "detail": "MySQL thread id 17485282, OS thread handle 140455451772672, query id 48549222 xxx root updating\ndelete from dead_lock_test where v1 = 5 and v2 = 5\n*** HOLDS THE LOCK:\nRECORD LOCKS space id 34691 page no 3 n bits 80 index PRIMARY of table `at_cloud_dba_001`.`dead_lock_test` trx id 690888 lock_mode X locks rec but not gap\nRecord lock, heap no 7 PHYSICAL RECORD: n_fields 5; compact format; info bits 0\n",
      "hold_locks": 3,
      "last_sec": 5,
      "occurrence_time": 1717398965000,
      "wait_locks": 3
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
