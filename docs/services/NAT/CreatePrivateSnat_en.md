# CreatePrivateSnat

This API is used to create an SNAT rule.

- Service: NAT (NAT)
- API Version: v2
- Request: `POST /v3/{{project_id}}/private-nat/snat-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --snat_rule.gateway_id
    required    string    body    Specifies the private NAT gateway ID.
  --snat_rule.transit_ip_ids.[N]
    required    array<string>    body    Specifies the ID list of transit IP addresses.
  --snat_rule.cidr
    optional    string    body    Specifies the CIDR block that matches the SNAT rule. Constraint: Either this parameter or virsubnet_id must be specified.
  --snat_rule.description
    optional    string    body    Provides supplementary information about the SNAT rule.
  --snat_rule.virsubnet_id
    optional    string    body    Specifies the ID of the subnet that matches the SNAT rule.
    Constraint: Either this parameter or cidr must be specified.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT CreatePrivateSnat --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT CreatePrivateSnat --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "snat_rule": {
      "cidr": "string",
      "description": "snat rule description",
      "gateway_id": "0adefb29-a6c2-48a5-8637-2be67fa03fec",
      "transit_ip_ids": [
        {}
      ],
      "virsubnet_id": "3faa719d-6d18-4ccb-a5c7-33e65a09663e"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud NAT CreatePrivateSnat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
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
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "request_id": "2937502e-73f9-4ba5-ae75-2293a0b35fb8",
  "snat_rule": {
    "cidr": "",
    "created_at": "2019-10-22T03:31:19",
    "description": "snat rule description",
    "gateway_id": "80da6f26-94eb-4537-97f0-5a56f4d04cfb",
    "id": "af4dbb83-7ca0-4ed1-b28b-668c1f9c6b81",
    "project_id": "cfa563efb77d4b6d9960781d82530fd8",
    "status": "ACTIVE",
    "transit_ip_associations": [
      {
        "transit_ip_address": "172.20.1.10",
        "transit_ip_id": "36a3049a-1682-48b3-b1cf-cb986a3350ef"
      }
    ],
    "updated_at": "2019-10-22T03:31:19",
    "virsubnet_id": "5b9ea497-727d-4ad0-a99e-3984b3f5aaed"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
