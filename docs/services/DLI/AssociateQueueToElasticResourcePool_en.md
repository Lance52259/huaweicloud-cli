# AssociateQueueToElasticResourcePool

This API is used to associate a queue with an elastic resource pool.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v3/{{project_id}}/elastic-resource-pools/{{elastic_resource_pool_name}}/queues`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --elastic_resource_pool_name
    required    string    path    Name of the elastic resource pool.
  --queue_name
    required    string    body    Queue name.
```

## Examples

```bash
hcloud DLI AssociateQueueToElasticResourcePool --cli-profile=profileName --project_id=value --elastic_resource_pool_name=value --queue_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": ""
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.0001",
  "error_msg": "Bad Request"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "DLI.0003",
  "error_msg": "Forbidden"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "DLI.0002",
  "error_msg": "Not Found"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DLI.0999",
  "error_msg": "Internal Server Error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
