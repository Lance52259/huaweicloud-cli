# ImportPolicyGroups

Imports a policy group in XML format.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/policy-groups/import`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --file
    optional    file    formData    The XML file for importing a policy group.
```

## Examples

1. Run `hcloud Workspace ImportPolicyGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ImportPolicyGroups --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ImportPolicyGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error code.
  error_msg
    string    Error message.
  error_detail
    string    Error details.
  encoded_authorization_message
    string    Encrypted detailed reason for rejection. You can call the API **decode-authorization-message** of STS to decrypt the reason.
  policy_group_name_list.[N].policy_group_name
    string    Policy group name.
  policy_group_name_list.[N].description
    string    Description.
  failed_policy_group_name_list.[N].policy_group_name
    string    Policy group name.
  failed_policy_group_name_list.[N].description
    string    Description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policy_group_name_list": [
    {
      "description": "",
      "policy_group_name": "policyGroup_a"
    },
    {
      "description": "",
      "policy_group_name": "policyGroup_b"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
