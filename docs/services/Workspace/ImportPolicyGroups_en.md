# ImportPolicyGroups

Imports a policy group in XML format.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/policy-groups/import`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --file
    optional    file    formData    The XML file for importing a policy group.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ImportPolicyGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ImportPolicyGroups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ImportPolicyGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
