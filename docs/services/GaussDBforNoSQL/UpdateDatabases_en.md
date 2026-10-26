# UpdateDatabases

This API is used to perform operations on GeminiDB instances.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/databases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --action
    required    string    body    Operation on the instance:
    
    flush: Delete data.
  --db_id
    optional    integer    body    ID of a database to be cleared. This parameter is valid only when action is set to flush.
```

## Examples

```bash
hcloud GaussDBforNoSQL UpdateDatabases --cli-profile=profileName --project_id=value --instance_id=value --action=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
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
