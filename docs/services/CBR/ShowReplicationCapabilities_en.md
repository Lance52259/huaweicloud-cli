# ShowReplicationCapabilities

This API is used to query the replication capability of the current region.

- Service: CBR (CBR)
- API Version: v1
- Request: `GET /v3/{{project_id}}/replication-capabilities`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CBR ShowReplicationCapabilities --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  regions.[N].name
    string    Region where the cloud service resides
  regions.[N].replication_destinations.[N]
    array<string>    List of supported destination regions
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "regions": [
    {
      "name": "southchina",
      "replication_destinations": [
        "cn-shenzhen-1",
        "cn-hk1"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
