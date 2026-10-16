# CreatePolicyTemplate

Creates a policy template.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/policy-groups/policy-template`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_group.description
    optional    string    body    Policy group description.
  --policy_group.policies
    optional    string    body    Policy.
  --policy_group.policy_group_name
    optional    string    body    Policy group name.
  --policy_group.policy_group_type
    optional    string    body    Policy group type.
```

## Examples

1. Run `hcloud Workspace CreatePolicyTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreatePolicyTemplate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "policy_group": {
      "description": "value",
      "policies": "value",
      "policy_group_name": "value",
      "policy_group_type": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CreatePolicyTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Policy group ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "089b2f9a3d80d3062f24c00ca4ed5cbd"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
