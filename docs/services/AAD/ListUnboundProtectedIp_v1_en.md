# ListUnboundProtectedIp

Querying Unbound Protected Ip

- Service: AAD (AAD)
- API Version: v1
- Request: `GET /v1/cnad/packages/{{package_id}}/unbound-protected-ips`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --package_id
    required    string    path    package id
  --limit
    optional    integer    query    Limit. Maximum number of records that can be returned.
  --offset
    optional    integer    query    Offset. The records after the offset are queried.
```

## Examples

```bash
hcloud AAD ListUnboundProtectedIp/v1 --cli-profile=profileName --package_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    The number of ips
  ips.[N].id
    string    The id of protected ip
  ips.[N].ip
    string    protected ip
  ips.[N].type
    string    -
  ips.[N].name
    string    name
  ips.[N].status
    integer    status:0 - normal, 1 - clean, 2 - blackhole
  ips.[N].status_detail.block_time
    integer    block time
  ips.[N].status_detail.unblock_time
    integer    unblock time
  ips.[N].policy_name
    string    policy name
  ips.[N].region
    string    region id
  ips.[N].package_id
    string    package id
  ips.[N].package_name
    string    package name
  ips.[N].tags
    string    TMS tags
  ips.[N].tag
    string    local tags
  ips.[N].is_resale
    boolean    default false, indicates whether the IP version is resold or not, and does not need to display policies and reports
  ips.[N].package_version
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ips": [
    {
      "id": "2b93b3ed-7aed-4b73-be77-d04318cbda5e",
      "ip": "100.85.112.111",
      "is_resale": false,
      "tags": "{}",
      "type": "EIP"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
