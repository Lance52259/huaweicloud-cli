# ListDatastores

This API is used to obtain database version information about a specified type of a DB instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/datastores/{{datastore_name}}/versions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --datastore_name
    required    string    path    Database type:
      - GeminiDB Cassandra instance,The value is cassandra.
      - GeminiDB Mongo instance,The value is mongodb.
      - GeminiDB Influx instance,The value is influxdb.
      - GeminiDB Redis  instance: The value is redis.
```

## Examples

```bash
hcloud GaussDBforNoSQL ListDatastores --cli-profile=profileName --project_id=value --datastore_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N]
    array<string>    Database version
      - GeminiDB Cassandra instance 3.11.
      - GeminiDB Mongo cluster 3.4 and replica set 4.0.
      - GeminiDB Influx instance 1.7
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "versions": [
    "3.11"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
