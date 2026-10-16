# ListRuleGroups

This API is used to query the sensitive data scanning rule groups based on a specified project ID.

- Service: DSC (DSC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sdg/server/scan/groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Page limit
  --offset
    optional    integer    query    Page number
```

## Examples

```bash
hcloud DSC ListRuleGroups --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of rule groups
  groups.[N].category
    string    Rule type, which can be built-in rule (BUILT_IN) or self-built rule (BUILT_SELF).
  groups.[N].delete_allowed
    boolean    Whether deletion is allowed
  groups.[N].group_desc
    string    Rule group description
  groups.[N].group_name
    string    Rule group name
  groups.[N].id
    string    Rule group ID
  groups.[N].rule_names
    string    Rule name
  groups.[N].task_names
    string    Scanning task name
  groups.[N].is_default
    boolean    Default or not
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "groups": [
    {
      "category": "private",
      "group_desc": "xxxx",
      "group_name": "xxxx",
      "id": "xxxxxxxxxxxx",
      "is_default": false,
      "rule_names": "xxxx"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
