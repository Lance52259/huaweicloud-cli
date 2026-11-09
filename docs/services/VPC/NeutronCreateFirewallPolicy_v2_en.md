# NeutronCreateFirewallPolicy

This API is used to create a network ACL policy. 

- Service: VPC (VPC)
- API Version: v2
- Request: `POST /v2.0/fwaas/firewall_policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --firewall_policy.audited
    optional    boolean    body    Audit flag.
  --firewall_policy.description
    optional    string    body    Network ACL policy description.
    The value can contain no more than 255 characters.
  --firewall_policy.firewall_rules.[N]
    optional    array<string>    body    Rules referenced by the network ACL policy.
  --firewall_policy.name
    optional    string    body    Network ACL policy name.
    The value can contain no more than 255 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC NeutronCreateFirewallPolicy/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronCreateFirewallPolicy/v2 --skeleton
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
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC NeutronCreateFirewallPolicy/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
      "3c0e6267-73df-4d9a-87a6-e226f2db2036"
    ],
    "id": "fed2d88f-d0e7-4cc5-bd7e-c495f67037b6",
    "name": "bobby_fwp1",
    "public": false,
    "tenant_id": "23c8a121505047b6869edf39f3062712"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
