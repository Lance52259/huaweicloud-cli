# AuthorizeAccessKeys

This API is used to grant the access permission of an application AK to a cryptographic service cluster.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dew/cpcs/cluster/{{cluster_id}}/authorize-access-keys`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cryptographic cluster to be bound to an application.
  --access_key_ids.[N]
    required    array<string>    body    ID list of application AKs to be authorized. If all AK permissions need to be granted to the application, input only element **all**, for example, ** {"access_key_ids": ["all"]}**.
  --app_id
    required    string    body    ID of the application to be bound.
```

## Examples

1. Run `hcloud CPCS AuthorizeAccessKeys --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS AuthorizeAccessKeys --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "access_key_ids": [
      {}
    ],
    "app_id": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CPCS AuthorizeAccessKeys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  access_keys.[N]
    array<string>    AK ID list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_keys": [
    "a6bbf0be-79f3-4f66-858a-0fdcb96dfbb3"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
