# ChangeRuleStatus

This API is used by an application to modify the status of a specific rule on the platform to activate or deactivate the rule.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `PUT /v5/iot/{{project_id}}/rules/{{rule_id}}/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --rule_id
    required    string    path    **Parameter description**: rule ID.
    **Value**: The value can contain a maximum of 32 characters. Only letters and digits are allowed.
  --status
    required    string    body    **Parameter description**: rule status.
    **Options**:
    - **active**: activated.
    - **inactive**: not activated.
```

## Examples

```bash
hcloud IoTDA ChangeRuleStatus --cli-profile=profileName --project_id=value --rule_id=value --status=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Parameter description**: rule status.
    **Options**:
    - **active**: activated.
    - **inactive**: not activated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "active"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
