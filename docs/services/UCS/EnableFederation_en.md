# EnableFederation

Enabling Fleet Federation

- Service: UCS (UCS)
- API Version: v1
- Request: `POST /v1/clustergroups/{{clustergroupid}}/federations`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clustergroupid
    required    string    path    Fleet ID
  --retryjoinall
    optional    boolean    query    Whether to add the cluster to the federation again.
```

## Examples

```bash
hcloud UCS EnableFederation --cli-profile=profileName --clustergroupid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 201)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
