# ListClusterManagerAuthState

Query the authorization status of the cluster interface

- Service: MRS (MRS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/manager-auth`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
```

## Examples

```bash
hcloud MRS ListClusterManagerAuthState/v2 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  auth_type
    number    Query the authorization type of a specified cluster interface, the value of 0 indicates normal authorization, and currently only normal authorization is available
  authorized
    boolean    Check if the cluster has enabled interface authorization
  expiration_time
    string    Expiration time of the cluster interface authorization
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auth_type": 0,
  "authorized": true,
  "expiration_time": 1765964423193
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
