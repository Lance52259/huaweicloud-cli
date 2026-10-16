# ListProtectedIp

Querying Protected Ip List

- Service: AAD (AAD)
- API Version: v1
- Request: `GET /v1/cnad/protected-ips`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ip
    optional    string    query    ip
  --limit
    optional    integer    query    Limit. Maximum number of records that can be returned.
  --offset
    optional    integer    query    Offset. The records after the offset are queried.
  --package_id
    optional    string    query    package id
  --policy_id
    optional    string    query    policy id
  --tag
    optional    string    query    tag
```

## Examples

1. Run `hcloud AAD ListProtectedIp/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AAD ListProtectedIp/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "ip": "value",
    "limit": 1,
    "offset": 1,
    "package_id": "value",
    "policy_id": "value",
    "tag": "value"
  }
}
```

```bash
hcloud AAD ListProtectedIp/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    the number of protected ips
  items.[N].id
    string    The id of protected ip
  items.[N].ip
    string    protected ip
  items.[N].type
    string    -
  items.[N].name
    string    name
  items.[N].status
    integer    status:0 - normal, 1 - clean, 2 - blackhole
  items.[N].status_detail.block_time
    integer    block time
  items.[N].status_detail.unblock_time
    integer    unblock time
  items.[N].policy_name
    string    policy name
  items.[N].region
    string    region id
  items.[N].package_id
    string    package id
  items.[N].package_name
    string    package name
  items.[N].tags
    string    TMS tags
  items.[N].tag
    string    local tags
  items.[N].is_resale
    boolean    default false, indicates whether the IP version is resold or not, and does not need to display policies and reports
  items.[N].package_version
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "id": "7f0e3af2-455a-4a47-b95c-49137794f0c5",
      "ip": "100.85.222.60",
      "is_resale": false,
      "package_id": "17f8f630-0714-4b3a-aedf-3983d7b98124",
      "package_name": "kxnkxn99",
      "package_version": "cnad_ip",
      "policy_name": "tesy",
      "region": "cn-north-7",
      "status": 0,
      "type": "EIP"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
