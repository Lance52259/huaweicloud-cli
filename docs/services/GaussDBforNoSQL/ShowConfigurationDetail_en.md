# ShowConfigurationDetail

This API is used to obtain information about parameters of a specified parameter template.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations/{{config_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --config_id
    required    string    path    Parameter Template ID.
```

## Examples

```bash
hcloud GaussDBforNoSQL ShowConfigurationDetail --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configuration_parameters": [
    {
      "description": "Number of concurrent read threads.",
      "name": "concurrent_reads",
      "readonly": true,
      "restart_required": true,
      "type": "integer",
      "value": "64",
      "value_range": "4-512"
    }
  ],
  "created": "2017-05-05T04:40:51+0800",
  "datastore_name": "cassandra",
  "datastore_version_name": "3.11",
  "description": "Default parameter group for cassandra 3.11",
  "id": "07fc12a8e0e94df7a3fcf53d0b5e1605pr06",
  "name": "default-cassandra-3.11",
  "updated": "2017-05-05T04:40:51+0800"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
