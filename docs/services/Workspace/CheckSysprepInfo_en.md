# CheckSysprepInfo

Checks the Sysprep version.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/sysprep`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_ids.[N]
    optional    array<string>    body    IDs of desktops on which operations are performed.
```

## Examples

1. Run `hcloud Workspace CheckSysprepInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CheckSysprepInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "desktop_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CheckSysprepInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  sysprep_infos.[N].desktop_id
    string    Desktop ID.
  sysprep_infos.[N].sysprep_version
    string    Sysprep version.
  sysprep_infos.[N].support_hibernate
    boolean    Whether hibernation is supported.
  sysprep_infos.[N].support_update_route
    boolean    Whether routes can be modified.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sysprep_infos": [
    {
      "desktop_id": "string",
      "support_hibernate": true,
      "support_update_route": true,
      "sysprep_version": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
