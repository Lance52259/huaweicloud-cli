# EnableClusterGroupPolicy

This API is used to enable the policy center for a fleet.

- Service: UCS (UCS)
- API Version: v1
- Request: `POST /v1/clustergroups/{{clustergroupid}}/policy`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clustergroupid
    required    string    path    Fleet ID
  --retry
    optional    string    query    Retrying starting policy management
```

## Examples

```bash
hcloud UCS EnableClusterGroupPolicy --cli-profile=profileName --clustergroupid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  jobID
    string    Job ID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "jobID": "19053556-483f-4f54-808d-af633690131d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
