# ListConfigurations

This API is used to obtain parameter templates, including all of the default and custom parameter templates.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud GaussDBforNoSQL ListConfigurations --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configurations": [
    {
      "created": "2019-05-15T11:53:34+0000",
      "datastore_name": "cassandra",
      "datastore_version_name": "3.11",
      "description": "configuration_test",
      "id": "887ea0d1bb0843c49e8d8e5a09a95652pr06",
      "mode": "Cluster",
      "name": "configuration_test",
      "updated": "2019-05-15T11:53:34+0000",
      "user_defined": true
    },
    {
      "created": "2019-05-27T03:38:51+0000",
      "datastore_name": "cassandra",
      "datastore_version_name": "3.11",
      "description": "Default parameter group for cassandra 3.11",
      "id": "3bc1e9cc0d34404b9225ed7a58fb284epr06",
      "mode": "Cluster",
      "name": "Default-Cassandra-3.11",
      "updated": "2019-05-27T03:38:51+0000",
      "user_defined": false
    }
  ],
  "count": 2,
  "quota": 100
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
