# ListConformancePacks

This API is used to query assignment packages.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/conformance-packs`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --conformance_pack_name
    optional    string    query    Specifies the assignment package name.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
```

## Examples

1. Run `hcloud Config ListConformancePacks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ListConformancePacks --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "conformance_pack_name": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud Config ListConformancePacks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": null
  },
  "value": [
    {
      "created_at": "2023-02-28T09:39:19Z",
      "deployment_id": "deployment_id_1234",
      "error_message": "policy assignments exceed quota",
      "id": "a0123456789",
      "name": "conformance_pack_name-e35r",
      "stack_id": "stack-id-1234",
      "stack_name": "stack-name-1234",
      "status": "CREATE_FAILED",
      "updated_at": "2023-02-28T09:39:19Z",
      "vars_structure": [
        {
          "var_key": "test",
          "var_value": "test"
        }
      ]
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
