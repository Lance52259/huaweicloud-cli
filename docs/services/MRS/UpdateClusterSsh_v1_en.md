# UpdateClusterSsh

Enable/Disable cluster node authorization

- Service: MRS (MRS)
- API Version: v1
- Request: `PUT /v1/cluster/{{cluster_id}}/ssh`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --cluster_id
    required    string    path    Cluster ID.
  --enable
    required    boolean    query    Enable/Disable cluster node authorization
  --expire_time
    optional    number    query    The authorization expiration time for enabling cluster node should only be provided when enable is set to true. If this value is not provided, the default authorization time is set to one day
```

## Examples

```bash
hcloud MRS UpdateClusterSsh/v1 --cli-profile=profileName --cluster_id=value --enable=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
