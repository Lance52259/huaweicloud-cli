# UpdatePrivateSnat

This API is used to update a specified SNAT rule.

- Service: NAT (NAT)
- API Version: v2
- Request: `PUT /v3/{{project_id}}/private-nat/snat-rules/{{snat_rule_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --snat_rule_id
    required    string    path    Specifies the SNAT rule ID.
  --snat_rule.description
    optional    string    body    Provides supplementary information about the SNAT rule.
  --snat_rule.transit_ip_ids.[N]
    optional    array<string>    body    Specifies the ID list of transit IP addresses.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT UpdatePrivateSnat --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT UpdatePrivateSnat --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "snat_rule": {
      "description": "snat rule description",
      "transit_ip_ids": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value",
    "snat_rule_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud NAT UpdatePrivateSnat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
  snat_rule.id
    string    Specifies the SNAT rule ID.
  snat_rule.project_id
    string    Specifies the project ID.
  snat_rule.gateway_id
    string    Specifies the private NAT gateway ID.
  snat_rule.cidr
    string    Specifies the CIDR block that matches the SNAT rule.
    Constraints:
    - Either this parameter or virsubnet_id must be specified.
    - The CIDR block cannot be the same as that of an existing SNAT rule.
  snat_rule.virsubnet_id
    string    Specifies the ID of the subnet that matches the SNAT rule.
    Constraint: Either this parameter or cidr must be specified.
  snat_rule.description
    string    Provides supplementary information about the SNAT rule.
  snat_rule.transit_ip_associations.[N].transit_ip_id
    string    Specifies the ID of the transit IP address.
  snat_rule.transit_ip_associations.[N].transit_ip_address
    string    Specifies the transit IP address.
  snat_rule.created_at
    string    Specifies when the SNAT rule was created. It is a UTC time in the yyyy-mm-ddThh:mm:ssZ format.
  snat_rule.updated_at
    string    Specifies when the SNAT rule was updated. It is a UTC time in the yyyy-mm-ddThh:mm:ssZ format.
  snat_rule.enterprise_project_id
    string    Specifies the enterprise project ID.
  snat_rule.status
    string    Specifies the SNAT rule status of a private NAT gateway.
    The value can be:
    - ACTIVE: The SNAT rule is running properly.
    - FROZEN: The SNAT rule is frozen.
    - INACTIVE: The SNAT rule is inactive.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "15bd32b2-1464-4817-b559-444d22499f6c",
  "snat_rule": {
    "cidr": "10.1.1.64/30",
    "created_at": "2019-10-22T03:31:19",
    "description": "my_snat_rule_update",
    "gateway_id": "80da6f26-94eb-4537-97f0-5a56f4d04cfb",
    "id": "af4dbb83-7ca0-4ed1-b28b-668c1f9c6b81",
    "project_id": "cfa563efb77d4b6d9960781d82530fd8",
    "status": "ACTIVE",
    "transit_ip_associations": [
      {
        "transit_ip_address": "172.20.1.98",
        "transit_ip_id": "bbe7c2e7-3bad-445b-a067-b30acce66053"
      }
    ],
    "updated_at": "2019-10-22T03:39:52",
    "virsubnet_id": ""
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
