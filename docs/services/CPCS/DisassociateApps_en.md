# DisassociateApps

This API is used to unbind a cryptographic service cluster from an application.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dew/cpcs/disassociate-apps`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_ids.[N]
    required    array<string>    body    ID list of applications to be unbound.
  --cluster_id
    required    string    body    ID of the cluster to be bound.
```

## Examples

1. Run `hcloud CPCS DisassociateApps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS DisassociateApps --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "app_ids": [
      {}
    ],
    "cluster_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPCS DisassociateApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cluster_id
    string    Cluster ID.
  app_id.[N]
    array<string>    Application ID list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_id": [
    "a6bbf0be-79f3-4f66-858a-0fdcb96dfbb3"
  ],
  "cluster_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfbb5"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
