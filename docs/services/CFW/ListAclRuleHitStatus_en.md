# ListAclRuleHitStatus

This API is used to obtain the number of rule hits and the last hit time.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cfw/{{fw_instance_id}}/acl-rule/hit-info/batch-query`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    path    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --rule_ids.[N]
    required    array<string>    body    **Definition**
    Rule ID, which can be obtained by calling the API for querying protection rules. Find the value in **data.records.rule_id** (The period [.] is used to separate different levels of objects).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud CFW ListAclRuleHitStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListAclRuleHitStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "rule_ids": [
      {}
    ]
  },
  "path": {
    "fw_instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CFW ListAclRuleHitStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.records.[N].rule_id
    string    **Definition**
    Rule ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.records.[N].rule_hit_count
    integer    **Definition**
    Number of rule hits.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.records.[N].rule_last_hit_time
    integer    **Definition**
    Hit time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "records": [
      {
        "rule_hit_count": 1,
        "rule_id": "93e4e0f8-45b0-42a3-a3f6-09a10943e823",
        "rule_last_hit_time": 13516541651
      }
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
