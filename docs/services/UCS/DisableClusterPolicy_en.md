# DisableClusterPolicy

This API is used to disable the policy center of a cluster.

- Service: UCS (UCS)
- API Version: v1
- Request: `DELETE /v1/clusters/{{clusterid}}/policy`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --clusterid
    required    string    path    Cluster ID
```

## Examples

```bash
hcloud UCS DisableClusterPolicy --cli-profile=profileName --clusterid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  "jobID": "b5ce50f7-c2c0-4939-a8de-57f40b468c70"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
