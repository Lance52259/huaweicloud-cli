# ShowRedisBigKeys

This API is used to query big keys of a GeminiDB Redis instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/big-keys`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --key_types.[N]
    optional    array<string>    body    **Definition**
    Big key type, which is a string list.
    **Constraints**
    N/A
    **Range**
    string, hash, zset, set, list, and stream
    **Default Value**
    N/A
  --limit
    optional    integer    body    **Definition**
    Maximum records to be queried.
    **Constraints**
    N/A
    **Range**
    1–100
    **Default Value**
    If this parameter is not transferred, the first 100 big keys are queried by default.
  --offset
    optional    integer    body    **Definition**
    Index position. If offset is set to N, the big key query starts from the N+1 piece of data.
    **Constraints**
    N/A
    **Range**
    ≥ 0
    **Default Value**
    If this parameter is not transferred, offset is set to 0 by default, indicating that the query starts from the first big key.
```

## Examples

1. Run `hcloud GaussDBforNoSQL ShowRedisBigKeys --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ShowRedisBigKeys --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "key_types": [
      {}
    ],
    "limit": 1,
    "offset": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ShowRedisBigKeys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "keys": [
    {
      "db_id": 0,
      "key_name": "a",
      "key_size": 12,
      "key_type": "String"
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
