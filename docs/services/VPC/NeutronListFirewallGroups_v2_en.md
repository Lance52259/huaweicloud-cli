# NeutronListFirewallGroups

This API is used to query all network ACLs accessible to the tenant submitting the request. A maximum of 2000 records can be returned for each query. If the number of records exceeds 2000, the pagination marker will be returned. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/fwaas/firewall_groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --description
    optional    array<string>    query    Filter by network ACL description.
  --egress_firewall_policy_id
    optional    string    query    Filter network ACLs by outbound policy ID.
  --id
    optional    array<string>    query    Filter by network ACL ID.
  --ingress_firewall_policy_id
    optional    string    query    Filter network ACLs by inbound policy ID.
  --limit
    optional    integer    query    Number of records on each page.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --name
    optional    array<string>    query    Filter by network ACL name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC NeutronListFirewallGroups/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronListFirewallGroups/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "description": [
      "value1"
    ],
    "egress_firewall_policy_id": "value",
    "id": [
      "value1"
    ],
    "ingress_firewall_policy_id": "value",
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC NeutronListFirewallGroups/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  firewall_groups.[N].id
    string    Network ACL ID.
  firewall_groups.[N].name
    string    Network ACL name.
    The value can contain no more than 255 characters.
  firewall_groups.[N].description
    string    Network ACL description.
    The value can contain no more than 255 characters.
  firewall_groups.[N].admin_state_up
    boolean    Whether the network ACL is controlled by the administrator.
  firewall_groups.[N].egress_firewall_policy_id
    string    ID of the outbound network ACL policy.
  firewall_groups.[N].ingress_firewall_policy_id
    string    ID of the inbound network ACL policy.
  firewall_groups.[N].ports.[N]
    array<string>    Ports associated with the network ACL.
  firewall_groups.[N].public
    boolean    Whether the network ACL can be shared by different tenants.
    The value can be true or false.
  firewall_groups.[N].status
    string    Network ACL status.
  firewall_groups.[N].tenant_id
    string    ID of the project that is associated with the network ACL.
  firewall_groups.[N].project_id
    string    ID of the project that is associated with the network ACL.
  firewall_groups.[N].created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  firewall_groups.[N].updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
  firewall_groups_links.[N].href
    string    API link
  firewall_groups_links.[N].rel
    string    Relationship between the API link and the API version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "firewall_groups": [
    {
      "admin_state_up": true,
      "created_at": "2018-09-12T08:24:14",
      "description": "",
      "egress_firewall_policy_id": null,
      "id": "cd600d47-0045-483f-87a1-5041ae2f513b",
      "ingress_firewall_policy_id": null,
      "name": "",
      "ports": [],
      "public": false,
      "status": "INACTIVE",
      "tenant_id": "23c8a121505047b6869edf39f3062712",
      "updated_at": "2018-09-12T08:24:14"
    },
    {
      "admin_state_up": true,
      "created_at": "2018-09-12T08:24:14",
      "description": "",
      "egress_firewall_policy_id": "d939df29-fe76-4089-90c3-3778e4d53141",
      "id": "ca971b45-70ce-4879-9734-b6cac1d00845",
      "ingress_firewall_policy_id": "d939df29-fe76-4089-90c3-3778e4d53141",
      "name": "fwg-1475475043",
      "ports": [],
      "public": false,
      "status": "INACTIVE",
      "tenant_id": "0af57070695044ea9a70f04779e6aa1f",
      "updated_at": "2018-09-12T08:24:14"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
