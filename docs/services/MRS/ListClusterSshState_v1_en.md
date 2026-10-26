# ListClusterSshState

Query the authorization status of cluster nodes

- Service: MRS (MRS)
- API Version: v1
- Request: `GET /v1/cluster/{{cluster_id}}/ssh`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --cluster_id
    required    string    path    Cluster ID.
```

## Examples

```bash
hcloud MRS ListClusterSshState/v1 --cli-profile=profileName --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sshOpsStat
    number    Query the authorization status of cluster nodes
    - -1:Cluster node authorization is not enabled
    - 0:Failed to enable cluster node authorization.
    - 1:Cluster node authorization has been enabled
    - 2:Cluster node authorization enabled
    - 3:The cluster node authorization is about to expire
    - 4:The cluster node authorization has expired
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sshOpsStat": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
