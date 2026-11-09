# UpdatePrivateNat

This API is used to update a private NAT gateway.

- Service: NAT (NAT)
- API Version: v2
- Request: `PUT /v3/{{project_id}}/private-nat/gateways/{{gateway_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --gateway_id
    required    string    path    Specifies the private NAT gateway ID.
  --gateway.description
    optional    string    body    Provides supplementary information about the private NAT gateway.
  --gateway.name
    optional    string    body    Specifies the private NAT gateway name.
    Only digits, letters, underscores (_), and hyphens (-) are allowed.
  --gateway.spec
    optional    string    body    Specifies the private NAT gateway specifications.
    The value can be:
    - Small: small
    - Medium: medium
    - Large: large
    - Extra-large: extra-large
    - Extra-xlarge: enterprise NAT gateway
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT UpdatePrivateNat --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT UpdatePrivateNat --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "gateway": {
      "description": "private-nat-gateway-description",
      "name": "private-nat-gateway-name",
      "spec": "Small"
    }
  },
  "path": {
    "gateway_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud NAT UpdatePrivateNat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  gateway.id
    string    Specifies the private NAT gateway ID.
  gateway.project_id
    string    Specifies the project ID.
  gateway.name
    string    Specifies the private NAT gateway name.
  gateway.description
    string    Provides supplementary information about the private NAT gateway.
  gateway.spec
    string    Specifies the private NAT gateway specifications.
    The value can be:
    - Small: small
    - Medium: medium
    - Large: large
    - Extra-large: extra-large
    - Extra-xlarge: enterprise NAT gateway
  gateway.status
    string    Specifies the private NAT gateway status.
    The value can be:
    - ACTIVE: The private NAT gateway is running properly.
    - FROZEN: The private NAT gateway is frozen.
    - INACTIVE：The private NAT gateway is inactive.
  gateway.created_at
    string    Specifies when the private NAT gateway was created. It is a UTC time in the yyyy-mm-ddThh:mm:ssZ format.
  gateway.updated_at
    string    Specifies when the private NAT gateway was updated. It is a UTC time in the yyyy-mm-ddThh:mm:ssZ format.
  gateway.downlink_vpcs.[N].vpc_id
    string    Specifies the ID of the VPC where the private NAT gateway resides.
  gateway.downlink_vpcs.[N].virsubnet_id
    string    Specifies the ID of the subnet where the private NAT gateway resides.
  gateway.downlink_vpcs.[N].ngport_ip_address
    string    Specifies the private IP address of the private NAT gateway.
  gateway.tags.[N].key
    string    Specifies any tag that is not included. Each tag can contain a maximum of 10 keys, and each key can contain a maximum of 10 values. The structure body cannot be missing, and the key cannot be left blank or set to an empty string. Keys must be unique and values of a key must be unique. Resources not identified by different keys are in OR relationship, and values in one tag are in OR relationship. If no filtering condition is specified, full data is returned.
  gateway.tags.[N].value
    string    Specifies the request ID.
  gateway.enterprise_project_id
    string    Specifies the ID of the enterprise project that is associated with the private NAT gateway when the private NAT gateway is created.
  gateway.rule_max
    integer    Specifies the maximum number of rules.
  gateway.transit_ip_pool_size_max
    integer    Specifies the maximum number of transit IP addresses in a transit IP address pool.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "gateway": {
    "created_at": "2019-04-22T08:47:13",
    "description": "private-nat-gateway-description",
    "downlink_vpcs": [
      {
        "virsubnet_id": "373979ee-f4f0-46c5-80e3-0fbf72646b70",
        "vpc_id": "3cb66d44-9f75-4237-bfff-e37b14d23ad2"
      }
    ],
    "enterprise_project_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
    "id": "14338426-6afe-4019-996b-3a9525296e11",
    "name": "private-nat-gateway-name",
    "project_id": "70505c941b9b4dfd82fd351932328a2f",
    "spec": "Medium",
    "status": "ACTIVE",
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      }
    ],
    "updated_at": "2019-04-22T08:47:13"
  },
  "request_id": "e7e3323e95b348708d26e68a0ddece71"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
