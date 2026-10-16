# ShowUnblockRecord

Querying Unblock Record

- Service: AAD (AAD)
- API Version: v1
- Request: `GET /v1/unblockservice/{{domain_id}}/unblock-record`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    domain id
  --end_time
    required    integer    query    end time
  --start_time
    required    integer    query    start time
```

## Examples

```bash
hcloud AAD ShowUnblockRecord/v1 --cli-profile=profileName --domain_id=value --end_time=1 --start_time=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  unblock_record.[N].ip
    string    ip
  unblock_record.[N].executor
    string    executor
  unblock_record.[N].block_id
    integer    block id
  unblock_record.[N].blocking_time
    integer    blocking time
  unblock_record.[N].unblocking_time
    integer    unblocking time
  unblock_record.[N].unblock_type
    string    unblocking type
  unblock_record.[N].status
    string    status
  unblock_record.[N].sort_time
    integer    sort time
  total
    integer    -
  domain_id
    string    domain id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain_id": "02753903d8994d8ea664166ed6b9cc24",
  "total": 8,
  "unblock_record": [
    {
      "block_id": 37090,
      "blocking_time": 1671069809245,
      "executor": "pianjiangtao",
      "ip": "100.93.15.45",
      "sort_time": 1671070811966,
      "status": "success",
      "unblock_type": "manual",
      "unblocking_time": 1671070811966
    },
    {
      "block_id": 37089,
      "blocking_time": 1671006261093,
      "executor": "System",
      "ip": "100.93.3.136",
      "sort_time": 167100981116,
      "status": "success",
      "unblock_type": "automatic",
      "unblocking_time": 1671009811163
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
