# ListBlockIps

Querying Block Ip List

- Service: AAD (AAD)
- API Version: v1
- Request: `GET /v1/unblockservice/{{domain_id}}/block-list`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    domain id
```

## Examples

```bash
hcloud AAD ListBlockIps/v1 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  blocking_list.[N].ip
    string    ip
  blocking_list.[N].blocking_time
    integer    blocking time
  blocking_list.[N].estimated_unblocking_time
    integer    estimated unblocking time
  blocking_list.[N].status
    string    status
  total
    integer    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "blocking_list": [
    {
      "blocking_time": 1672110604844,
      "estimated_unblocking_time": 1672114204823,
      "ip": "100.93.15.45",
      "status": "blocking"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
