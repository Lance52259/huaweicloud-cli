# ListAgencies

Queries agencies.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/agencies`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    optional    string    query    Operation type. Options:
    - **CREATE**
    - **FIX**
  --scene
    optional    string    query    Agency scenario. Use commas (,) to separate multiple scenarios.
    - **WORKSPACE**: Workspace
    - **CLOUD_GAME**: cloud gaming
    - **CLOUD_STORAGE**: cloud storage
    - **SCREEN_RECORD**: screen recording audit
```

## Examples

```bash
hcloud Workspace ListAgencies --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  existing_agencies.[N].name
    string    Name.
  existing_agencies.[N].id
    string    Agency ID.
  existing_agencies.[N].scene
    string    Agency scenario.
  existing_agencies.[N].permissions.[N].system_permission_display_names.[N]
    array<string>    Displayed permission name.
  existing_agencies.[N].permissions.[N].wanted_system_permission_display_names.[N]
    array<string>    Displayed permission name.
  existing_agencies.[N].permissions.[N].should_have_system_permission_display_names.[N]
    array<string>    Displayed permission name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "existing_agencies": [
    {
      "name": "ServiceLinkedAgencyForWorkspace",
      "permissions": [
        {
          "should_have_system_permission_display_names": [
            "WorkspaceServiceLinkedAgencyPolicy"
          ],
          "system_permission_display_names": [
            "WorkspaceServiceLinkedAgencyPolicy"
          ],
          "wanted_system_permission_display_names": []
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
