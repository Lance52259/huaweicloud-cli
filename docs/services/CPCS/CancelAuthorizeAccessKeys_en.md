# CancelAuthorizeAccessKeys

This API is used to revoke the AK grant from a cryptographic service cluster.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dew/cpcs/cluster/{{cluster_id}}/de-authorize-access-keys`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cryptographic cluster from which the access permission to be revoked.
  --access_key_ids.[N]
    required    array<string>    body    ID list of AKs to be disassociated. If all AKs need to be disassociated, input only element **all**, for example, body ** {"access_key_ids": ["all"]}**.
  --app_id
    required    string    body    Application ID.
```

## Examples

1. Run `hcloud CPCS CancelAuthorizeAccessKeys --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS CancelAuthorizeAccessKeys --skeleton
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
hcloud CPCS CancelAuthorizeAccessKeys --cli-profile=profileName --cli-jsonInput=request.json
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
    "all"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
