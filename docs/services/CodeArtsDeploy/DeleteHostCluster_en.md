# DeleteHostCluster

This API is used to delete a host cluster.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `DELETE /v1/resources/host-groups/{{group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    Host cluster ID
```

## Examples

```bash
hcloud CodeArtsDeploy DeleteHostCluster --cli-profile=profileName --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  id
    string    Host cluster ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "f8421b5e91684258afc1d92ec46f67a2",
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
