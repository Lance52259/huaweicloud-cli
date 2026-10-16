# AssociateApps

This API is used to create a binding relationship between a cryptographic service cluster and an application.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dew/cpcs/associate-apps`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    required    string    body    ID of the application to be bound.
  --cluster_id
    required    string    body    ID of the cluster to be bound.
```

## Examples

```bash
hcloud CPCS AssociateApps --cli-profile=profileName --project_id=value --app_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cluster_id
    string    Cluster ID.
  app_id
    string    Application ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcc4",
  "cluster_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfbb5"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
