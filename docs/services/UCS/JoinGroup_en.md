# JoinGroup

This API is used to add a cluster to a fleet.

- Service: UCS (UCS)
- API Version: v1
- Request: `POST /v1/clusters/{{clusterid}}/join`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clusterid
    required    string    path    Cluster ID
  --clusterGroupID
    required    string    body    ID of the fleet that the cluster is added to
```

## Examples

```bash
hcloud UCS JoinGroup --cli-profile=profileName --clusterid=value --clusterGroupID=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
