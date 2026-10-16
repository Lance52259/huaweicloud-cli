# ListAdvancedIpsRules

This API is used to query frequency IPS rule information.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/advanced-ips-rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --object_id
    required    string    query    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If **type** is **0**, **object_id** is the ID of a protected object on the Internet border. If **type** is **1**, **object_id** is the ID of a protected object on the VPC border. Here, a protected object ID whose **type** is **1** is used. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
```

## Examples

```bash
hcloud CFW ListAdvancedIpsRules --cli-profile=profileName --project_id=value --object_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.advanced_ips_rules.[N].action
    integer    Action: **0** (only record logs), **1** (block sessions), or **2** (block IP addresses).
  data.advanced_ips_rules.[N].ips_rule_id
    string    Frequency-based IPS rule ID.
  data.advanced_ips_rules.[N].ips_rule_type
    integer    IPS rule type: **0** (sensitive directory scan), or **1** (reverse shell).
  data.advanced_ips_rules.[N].param
    string    JSON string used to define a frequency-based IPS rule.
  data.advanced_ips_rules.[N].status
    integer    Frequency-based IPS rule status: **0** (disabled), **1** (enabled).
  data.total
    integer    Total number of frequency-based IPS rules.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "advanced_ips_rules": [
      {
        "action": 0,
        "ips_rule_id": "7d453586-524f-4a1d-a827-34d80389378f",
        "ips_rule_type": 0,
        "param": "{\"mode\":0}",
        "status": 1
      },
      {
        "action": 0,
        "ips_rule_id": "ed184f33-b4e2-4c42-9562-313563e60b7c",
        "ips_rule_type": 1,
        "param": "{\"threshold\":10}",
        "status": 1
      }
    ],
    "total": 2
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
