# ShowL7rule

This API is used to query details about a forwarding rule in a forwarding policy using its ID.

- Service: ELB (ELB)
- API Version: v2
- Request: `GET /v2/{{project_id}}/elb/l7policies/{{l7policy_id}}/rules/{{l7rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --l7policy_id
    required    string    path    Specifies the forwarding policy ID.
  --l7rule_id
    required    string    path    Specifies the forwarding rule ID.
```

## Examples

```bash
hcloud ELB ShowL7rule/v2 --cli-profile=profileName --project_id=value --l7policy_id=value --l7rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  rule.id
    string    Specifies the forwarding rule ID.
  rule.provisioning_status
    string    Specifies the provisioning status of the forwarding rule. This parameter is reserved. The default value is **ACTIVE**.
  rule.tenant_id
    string    Specifies the ID of the project where the forwarding rule is used.
  rule.project_id
    string    Specifies the ID of the project where the forwarding rule is used.
  rule.admin_state_up
    boolean    Specifies the administrative status of the forwarding rule. This parameter is reserved. The default value is **true**.
  rule.type
    string    Specifies the match content of a forwarding rule.
  rule.compare_type
    string    Specifies how requests are matched with the domain name or URL. + If **type** is set to **HOST_NAME**, this parameter can only be set to **EQUAL_TO**. + If **type** is set to **PATH**, the value can be **REGEX**, **STARTS_WITH**, or **EQUAL_TO**.
  rule.invert
    boolean    Specifies whether reverse matching is supported. The value is fixed at **false**. This parameter can be updated but the change remains invalid.
  rule.key
    string    Specifies the key of the match content. This parameter will not take effect if **type** is set to **HOST_NAME** or **PATH**. This parameter can be updated but the change remains invalid.
  rule.value
    string    Specifies the value of the match content. The value cannot contain spaces. Note: + When **type** is set to **HOST_NAME**, the value can contain a maximum of 100 characters, contains only letters, digits, hyphens (-), and periods (.), and must start with a letter or digit. + When **type** is set to **PATH**, the value can contain a maximum of 128 characters. + When **compare_type** is set to **STARTS_WITH** or**EQUAL_TO**, the value must start with a slash (/) and can contain only letters, digits, and special characters: _~';@^-%#&$.*+?,=!:| \/()[]{}.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rule": {
    "admin_state_up": true,
    "compare_type": "EQUAL_TO",
    "id": "67d8a8fa-b0dd-4bd4-a85b-671db19b2ef3",
    "invert": false,
    "key": null,
    "project_id": "a31d2bdcf7604c0faaddb058e1e08819",
    "provisioning_status": "ACTIVE",
    "tenant_id": "a31d2bdcf7604c0faaddb058e1e08819",
    "type": "PATH",
    "value": "/index.html"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
