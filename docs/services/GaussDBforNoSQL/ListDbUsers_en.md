# ListDbUsers

This API is used to obtain the GeminiDB Redis database account list.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/redis/instances/{{instance_id}}/db-users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --limit
    optional    integer    query    Maximum records to be queried.
    - The value ranges from 1 to 100.
    - If this parameter is not transferred, the first 100 records are queried by default.
  --name
    optional    string    query    Database account name. If this parameter is transferred, information about a specified account is queried. Otherwise, information about all database accounts is returned.
  --offset
    optional    integer    query    Index offset.
    - The query starts from the next piece of data indexed by this parameter. The value is 0 by default.
    - The value must be a positive integer.
```

## Examples

1. Run `hcloud GaussDBforNoSQL ListDbUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListDbUsers --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforNoSQL ListDbUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 2,
  "users": [
    {
      "databases": [
        "1",
        "2"
      ],
      "name": "db_user1",
      "privilege": "ReadWrite",
      "type": "rwuser"
    },
    {
      "databases": [
        "1",
        "2"
      ],
      "name": "db_user2",
      "privilege": "ReadWrite",
      "type": "acluser"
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
