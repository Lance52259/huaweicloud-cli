# ListConfigurationDatastores

This API is used to query API that support parameter templates.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations/datastores`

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
hcloud GaussDBforNoSQL ListConfigurationDatastores --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datastores": [
    {
      "datastore_name": "mongodb",
      "mode": "ReplicaSet",
      "version": "4.0"
    },
    {
      "datastore_name": "influxdb",
      "mode": "InfluxdbCluster",
      "version": "1.8"
    },
    {
      "datastore_name": "cassandra",
      "mode": "ReplicaCircle",
      "version": "3.11"
    },
    {
      "datastore_name": "redis",
      "mode": "RedisCluster",
      "version": "5.0"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
