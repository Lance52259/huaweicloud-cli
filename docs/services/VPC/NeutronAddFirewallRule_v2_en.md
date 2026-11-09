# NeutronAddFirewallRule

This API is used to insert a network ACL rule to a network ACL policy. 

- Service: VPC (VPC)
- API Version: v2
- Request: `PUT /v2.0/fwaas/firewall_policies/{{firewall_policy_id}}/insert_rule`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --firewall_policy_id
    required    string    path    Network ACL policy ID
  --firewall_rule_id
    required    string    body    Network ACL rule ID.
  --insert_after
    optional    string    body    The insert_after parameter indicates the rule that has already been associated with a policy. A new rule will be inserted after the rule associated with a policy. If both the insert_after and insert_before parameters are specified, the insert_after parameter will be ignored.
  --insert_before
    optional    string    body    The insert_before parameter indicates the rule that has already been associated with a policy. A new rule will be inserted before the rule associated with a policy. If both the insert_after and insert_before parameters are specified, the insert_after parameter will be ignored.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC NeutronAddFirewallRule/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronAddFirewallRule/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "firewall_rule_id": "a7dea4c9-21db-4640-aaca-da0209c9ad62",
    "insert_after": "a7dea4c9-21db-4640-aaca-da0209c9ad62",
    "insert_before": "a7dea4c9-21db-4640-aaca-da0209c9ad62"
  },
  "path": {
    "firewall_policy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC NeutronAddFirewallRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Network ACL policy ID.
  name
    string    Network ACL policy name.
  description
    string    Network ACL policy description.
    The value can contain no more than 255 characters.
  firewall_rules.[N]
    array<string>    IDs of rules associated with the network ACL policy.
  audited
    boolean    Each time the policy or the associated rules are changed, this parameter will be set to False.
  public
    boolean    Whether the network ACL policy is visible to other network ACL policies.
    The value can be true (visible) and false (invisible).
  tenant_id
    string    ID of the project that is associated with the network ACL policy.
  project_id
    string    ID of the project that is associated with the network ACL policy.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "audited": false,
  "description": "",
  "firewall_rules": [
    "b8243448-cb3c-496e-851c-dadade4c161b",
    "0f82b221-8cd6-44bd-9dfc-0e118fa7b6b1"
  ],
  "id": "afc52ce9-5305-4ec9-9feb-44feb8330341",
  "name": "test-policy",
  "project_id": "23c8a121505047b6869edf39f3062712",
  "public": false,
  "tenant_id": "23c8a121505047b6869edf39f3062712"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
