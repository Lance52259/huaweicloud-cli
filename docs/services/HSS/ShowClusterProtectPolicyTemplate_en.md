# ShowClusterProtectPolicyTemplate

This API is used to query a cluster protection policy template.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container/clusters/protection-policy-templates/{{policy_template_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_template_id
    required    string    path    Policy template ID
  --enterprise_project_id
    optional    string    query    Specifies the ID of the enterprise project that the server belongs to.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
```

## Examples

```bash
hcloud HSS ShowClusterProtectPolicyTemplate --cli-profile=profileName --project_id=value --policy_template_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    Template ID.
    **Range**
    The value can contain 0 to 128 characters.
  template_name
    string    **Definition**
    Template name.
    **Range**
    Character length: 1 to 255
  template_type
    string    **Definition**
    Template type.
    **Range**
    The value can contain 1 to 16 characters.
  description
    string    **Definition**
    Description.
    **Range**
    The value can contain 0 to 2,048 characters.
  target_kind
    string    **Definition**
    Types of resources that a policy template applies to. Multiple resource types are separated by semicolons (;).
    **Range**
    Character length: 1 to 255
  tag
    string    **Definition**
    Tag.
    **Range**
    The value contains 0 to 2,048 characters.
  level
    string    **Definition**
    Recommendation
    **Range**
    The value contains 1 to 6 characters.
  constraint_template
    string    **Definition**
    Policy template content.
    **Range**
    1 to 65,535 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "constraint_template": "xxx",
  "description": "string",
  "id": "string",
  "level": "string",
  "tag": "string",
  "target_kind": "Deployment;ReplicaSet;CronJob",
  "template_name": "string",
  "template_type": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
