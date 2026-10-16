# DeleteAclRule

This API is used to delete an ACL rule.

- Service: CFW (CFW)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/acl-rule/{{acl_rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --acl_rule_id
    required    string    path    **Definition**:
    Rule ID, which is the unique ID generated after a rule is created. You can obtain the rule ID by calling the [API for querying protection rules](ListAclRules.xml). Find the value in the returned **data.records.rule_id**. (The period [.] is used to separate different levels of objects).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**:
    Enterprise project ID. If you plan enterprise projects based on your organization's plan, each enterprise project will have such an ID. After this parameter is configured, you can filter assets by enterprise project. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
     0
  --fw_instance_id
    optional    string    query    **Definition**:
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**:
    N/A
    **Range**:
    32-bit UUID
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud CFW DeleteAclRule --cli-profile=profileName --project_id=value --acl_rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    **Definition**:
    Rule ID
    **Range**:
    N/A
  data.name
    string    **Definition**:
    Rule
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "ceaa0407-b9c8-4dfd-9eca-b6ead2dfd031",
    "name": "name"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00900016",
  "error_msg": "Import is in progress. Please wait until it is complete."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
