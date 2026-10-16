# UpdateClusterSsh

Enable/Disable cluster node authorization

- Service: MRS (MRS)
- API Version: v1
- Request: `PUT /v1/cluster/{{cluster_id}}/ssh`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
