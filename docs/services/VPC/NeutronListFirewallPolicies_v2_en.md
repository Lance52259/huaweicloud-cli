# NeutronListFirewallPolicies

This API is used to query all network ACL policies accessible to the tenant submitting the request. A maximum of 2000 records can be returned for each query. If the number of records exceeds 2000, the pagination marker will be returned. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/fwaas/firewall_policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --description
    optional    array<string>    query    Filter network ACL policies by description.
  --id
    optional    array<string>    query    Filter network ACL policies by ID.
  --limit
    optional    integer    query    Number of records on each page.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --name
    optional    array<string>    query    Filter network ACL policies by name.
  --tenant_id
    optional    string    query    Filter network ACL policies by tenant ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC NeutronListFirewallPolicies/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronListFirewallPolicies/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "description": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "tenant_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC NeutronListFirewallPolicies/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  firewall_policies.[N].audited
    boolean    Audit flag.
  firewall_policies.[N].description
    string    Network ACL policy description.
  firewall_policies.[N].firewall_rules.[N]
    array<string>    Rules referenced by the network ACL policy.
  firewall_policies.[N].id
    string    Network ACL policy UUID.
  firewall_policies.[N].name
    string    Network ACL policy name.
  firewall_policies.[N].public
    boolean    Whether the network ACL policy can be shared by different tenants.
  firewall_policies.[N].tenant_id
    string    Project ID
  firewall_policies.[N].project_id
    string    Project ID
  firewall_policies_links.[N].href
    string    API link
  firewall_policies_links.[N].rel
    string    Relationship between the API link and the API version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "firewall_policies": [
    {
      "audited": false,
      "description": "",
      "firewall_rules": [
        "6c6803e0-ca8c-4aa9-afb3-4f89275b6c32"
      ],
      "id": "6b70e321-0c21-4b83-bb8a-a886d1414a5f",
      "name": "fwp1",
      "project_id": "23c8a121505047b6869edf39f3062712",
      "public": false,
      "tenant_id": "23c8a121505047b6869edf39f3062712"
    },
    {
      "audited": false,
      "description": "",
      "firewall_rules": [
        "6c6803e0-ca8c-4aa9-afb3-4f89275b6c32"
      ],
      "id": "fce92002-5a15-465d-aaca-9b44453bb738",
      "name": "fwp2",
      "public": false,
      "tenant_id": "23c8a121505047b6869edf39f3062712"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
