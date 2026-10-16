# CopyAiPolicyGroup

This API is used to copy a policy group.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/ai/policy/groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    body    **Definition**
    Policy group ID.
    **Constraints**
    Mandatory
    **Range**
    The value can contain 1 to 20 characters.
    **Default Value**
    N/A
  --group_name
    required    string    body    **Definition**
    Policy group name.
    **Constraints**
    Mandatory
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Policy description.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud HSS CopyAiPolicyGroup --cli-profile=profileName --project_id=value --group_id=value --group_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  group_id
    string    **Definition**
    Policy group ID.
    **Range**
    The value can contain 1 to 20 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group_id": "2058436565955923968"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
