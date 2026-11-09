# SwitchInstanceVpc

This API is used to change the VPC a CBH instance belongs to.

- Service: CBH (CBH)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/cbs/instance/vpc`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --network.security_groups.[N].id
    required    string    body    ID of the security group that the CBH instance belongs to. The value consists of letters, digits, and underscores (_).
  --network.subnet_id
    required    string    body    Subnet ID, which consists of letters, digits, and underscores (_).
  --network.vpc_id
    required    string    body    ID of the VPC to which the ECS belongs. The value is in UUID format.
    
    You can obtain the VPC ID from the management console or by following the instructions provided in "Querying VPCs" in *Virtual Private Cloud API Reference*.
    
    Example: 03211ecf-xxxx-4306-xxxx-6e939bfxxxxx
  --server_id
    required    string    body    ID of the instance for which you want to change the VPC it belongs to.
  --network.private_ip.floating_ip
    optional    string    body    Floating IP address.
  --network.private_ip.ip
    optional    string    body    Private IP address.
  --network.private_ip.slave_ip
    optional    string    body    Private IP address of standby instance.
  --network.public_ip.id
    optional    string    body    ID of the EIP.
  --network.public_ip.public_eip
    optional    string    body    Elastic IP address.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBH SwitchInstanceVpc/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBH SwitchInstanceVpc/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "network": {
      "private_ip": {
        "floating_ip": "string",
        "ip": "string",
        "slave_ip": "string"
      },
      "public_ip": {
        "id": "string",
        "public_eip": "string"
      },
      "security_groups": [
        {
          "id": "string"
        }
      ],
      "subnet_id": "string",
      "vpc_id": "string"
    },
    "server_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBH SwitchInstanceVpc/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "description": "Incorrect request parameters.",
  "error_code": 400
}
```
### Error response example (HTTP 401)

```json
{
  "description": "Failed to verify the token.",
  "error_code": 401
}
```
### Error response example (HTTP 403)

```json
{
  "description": "Permissions required.",
  "error_code": 403
}
```
### Error response example (HTTP 404)

```json
{
  "description": "Not CBH instances found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
