# ShowLayoutWizardByField

This API is used to query layout page details.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/layouts/wizards`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --field_id
    required    string    query    Layout field ID.
  --layout_id
    required    string    query    Layout ID.
```

## Examples

```bash
hcloud SecMaster ShowLayoutWizardByField/v1 --cli-profile=profileName --project_id=value --workspace_id=value --field_id=value --layout_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Response information.
  data.create_time
    string    Creation time.
  data.creator_id
    string    Creator ID.
  data.description
    string    Description.
  data.en_description
    string    English description.
  data.id
    string    Layout ID.
  data.wizard_json
    string    Layout page information.
  data.name
    string    Layout name.
  data.en_name
    string    Name in English.
  data.update_time
    string    Update time.
  data.project_id
    string    Tenant ID.
  data.workspace_id
    string    Workspace ID.
  data.is_binding
    boolean    Whether the button has been associated.
  data.binding_button.[N].button_id
    string    Button ID.
  data.binding_button.[N].button_name
    string    Button name.
  data.is_built_in
    boolean    Whether the page is a system page.
  data.boa_version
    string    BOA base version.
  data.version
    string    SecMaster edition.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "data": {
    "boa_version": "v3",
    "create_time": "2025-06-30T20:01:25Z+0800",
    "creator_id": "system",
    "description": "domain",
    "en_description": "Built-in,Domain",
    "en_name": "Domain",
    "id": "fc574642-7a4d-32bb-bb6f-ddcfb74624d9",
    "is_binding": true,
    "project_id": "25895222e8744afa985c93dab6341da6",
    "update_time": "2025-06-30T20:01:25Z+0800",
    "version": "25.2.0",
    "wizard_json": "test",
    "workspace_id": "7e0f8248-5799-465e-9d94-9ff07f4b800d"
  },
  "message": "Error message"
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
