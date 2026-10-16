# UpdateSecurityRuleEnableStatus

Updating the data classification rule's enabled status by rule id

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/security/data-classification/rule/switch-status/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --id
    required    string    path    rule id
  --enable
    optional    boolean    body    enable the status of a rule
```

## Examples

```bash
hcloud DataArtsStudio UpdateSecurityRuleEnableStatus --cli-profile=profileName --project_id=value --workspace=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  rule_id
    string    rule id
  rule_name
    string    rule name
  enabled
    boolean    indicating the enabled status of a rule
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enabled": true,
  "rule_id": "8a9480a58b0d64a1018b137553670006",
  "rule_name": "Special_Administrative_Region"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
