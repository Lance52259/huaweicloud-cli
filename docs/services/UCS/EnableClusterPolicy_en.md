# EnableClusterPolicy

This API is used to enable the policy center for a cluster.

- Service: UCS (UCS)
- API Version: v1
- Request: `POST /v1/clusters/{{clusterid}}/policy`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clusterid
    required    string    path    Cluster ID
  --retry
    optional    string    query    Retrying starting the policy center
```

## Examples

```bash
hcloud UCS EnableClusterPolicy --cli-profile=profileName --clusterid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  jobID
    string    Job ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobID": "5a61ec6b-16d0-4232-839a-3da995a73e4d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
