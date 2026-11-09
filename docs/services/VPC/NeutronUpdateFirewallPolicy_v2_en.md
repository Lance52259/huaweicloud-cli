# NeutronUpdateFirewallPolicy

This API is used to update a network ACL policy. 

- Service: VPC (VPC)
- API Version: v2
- Request: `PUT /v2.0/fwaas/firewall_policies/{{firewall_policy_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --firewall_policy_id
    required    string    path    Network ACL policy ID
  --firewall_policy.audited
    optional    boolean    body    Audit flag.
  --firewall_policy.description
    optional    string    body    Network ACL policy description.
    The value can contain no more than 255 characters.
  --firewall_policy.firewall_rules.[N]
    optional    array<string>    body    Rules associated with the network ACL policy.
  --firewall_policy.name
    optional    string    body    Network ACL policy name.
    The value can contain no more than 255 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC NeutronUpdateFirewallPolicy/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronUpdateFirewallPolicy/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "firewall_policy": {
      "audited": false,
      "description": "description-01",
      "firewall_rules": [
        {}
      ],
      "name": "name-01"
    }
  },
  "path": {
    "firewall_policy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC NeutronUpdateFirewallPolicy/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  firewall_policy.audited
    boolean    Audit flag.
  firewall_policy.description
    string    Network ACL policy description.
  firewall_policy.firewall_rules.[N]
    array<string>    Rules referenced by the network ACL policy.
  firewall_policy.id
    string    Network ACL policy UUID.
  firewall_policy.name
    string    Network ACL policy name.
  firewall_policy.public
    boolean    Whether the network ACL policy can be shared by different tenants.
  firewall_policy.tenant_id
    string    Project ID
  firewall_policy.project_id
    string    Project ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "firewall_policy": {
    "audited": false,
    "description": "",
    "firewall_rules": [
      "0f82b221-8cd6-44bd-9dfc-0e118fa7b6b1"
    ],
    "id": "2fb0e81f-9f63-44b2-9894-c13a3284594a",
    "name": "test-policy",
    "public": false,
    "tenant_id": "23c8a121505047b6869edf39f3062712"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
