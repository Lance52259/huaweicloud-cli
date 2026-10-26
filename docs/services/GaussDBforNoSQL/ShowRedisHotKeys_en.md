# ShowRedisHotKeys

This API is used to query hot keys of a GeminiDB Redis instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/hot-keys`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID。
  --limit
    optional    integer    query    **Definition:**
    Maximum records to be queried.
    **Constraints:**
    N/A
    **Range:**
    1~50
    **Default Value:**
    50
  --offset
    optional    integer    query    **Definition:**
    Index position. If offset is set to N, the hot key information is queried from the N+1 piece of data.
    **Constraints:**
    N/A
    **Range:**
    ≥ 0
    **Default Value:**
    0
```

## Examples

```bash
hcloud GaussDBforNoSQL ShowRedisHotKeys --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "keys": [
    {
      "command": "set",
      "db_id": 0,
      "name": "address",
      "qps": 3000,
      "type": "String"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
