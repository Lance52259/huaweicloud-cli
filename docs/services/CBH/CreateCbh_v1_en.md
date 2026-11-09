# CreateCbh

This API is used to create a CBH instance. Before creating a CBH instance subscription order, call this API to create a CBH instance.

- Service: CBH (CBH)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cbs/instance/create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server.availability_zone
    required    string    body    AZ where the CBH instance is created. 
    You can view [Regions and Endpoints] (https://developer.huaweicloud.com/intl/en-us/endpoint).
  --server.bastion_type
    required    string    body    CBH instance specifications
  --server.flavor_ref
    required    string    body    CBH instance specification ID. The format is "cbh.Edition.Asset specifications", for example: 
    - **cbh.basic.50**
    - **cbh.enhance.50**
    For more specifications, see [CBH Instance Editions](https://support.huaweicloud.com/intl/en-us/productdesc-cbh/cbh_01_0010.html).
  --server.hx_password
    required    string    body    Password for logging in to the CBH instance. The password can contain 8 to 32 characters. It cannot contain **amdin**, **nidma**, or uppercase letters. It must contain three types of the following characters: uppercase, lowercase, digits, and special characters.
  --server.instance_name
    required    string    body    CBH instance name. Value range: 
    It can contain 1 to 64 characters, including only letters, digits, underscores (_), and hyphens (-). 
    Example: CBH-6b8e
  --server.nics.[N].subnet_id
    required    string    body    Subnet ID, which consists of letters, digits, and underscores (_).
  --server.region
    required    string    body    ID of the region where the cloud service is located.
  --server.security_groups.[N].id
    required    string    body    Security group ID, which consists of letters, digits, and underscores (_).
  --server.vpc_id
    required    string    body    ID of the VPC to which the ECS belongs. The value is in UUID format. 
    You can obtain the VPC ID from the console or by referring to section **Querying a VPC** in the *Virtual Private Cloud API Reference*. 
    Example: 03211ecf-697e-4306-a7a0-6e939bf948de
  --server.comment
    optional    string    body    CBH instance description details
  --server.enterprise_project_id
    optional    string    body    Enterprise project ID. The default value is 0.
  --server.ipv6_enable
    optional    boolean    body    Whether IPv6 addresses are supported. If this parameter is not specified, the default value is **false**.
  --server.nics.[N].ip_address
    optional    string    body    IP address. If the value of this parameter is left blank or is set to an empty string, the IP address is automatically assigned.
  --server.public_ip.id
    optional    string    body    You can provide the ID of the assigned EIP or the EIP.
  --server.public_ip.public_eip
    optional    string    body    IP address mapped to the ID of the assigned EIP.
  --server.slave_availability_zone
    optional    string    body    AZ where the standby CBH instance is created. 
    You can view [Regions and Endpoints] (https://developer.huaweicloud.com/intl/en-us/endpoint).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBH CreateCbh/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBH CreateCbh/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "server": {
      "availability_zone": "string",
      "bastion_type": "string",
      "comment": "string",
      "enterprise_project_id": "string",
      "flavor_ref": "string",
      "hx_password": "string",
      "instance_name": "string",
      "ipv6_enable": true,
      "nics": [
        {
          "ip_address": "string",
          "subnet_id": "string"
        }
      ],
      "public_ip": {
        "id": "string",
        "public_eip": "string"
      },
      "region": "string",
      "security_groups": [
        {
          "id": "string"
        }
      ],
      "slave_availability_zone": "string",
      "vpc_id": "string"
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
hcloud CBH CreateCbh/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_key
    integer    Specifies the key of the CBH instance.
  slave_instance_key
    integer    Specifies the key of the standby CBH instance. (The current field is not enabled. The default value null is returned.)
  request_info
    integer    Information about the CBH instance is displayed.
  job_id
    integer    Job ID. (The current field is not enabled. The default value null is returned.)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_key": "4730",
  "jobId": null,
  "request_info": "success",
  "slaveInstanceKey": null
}
```
### Error response example (HTTP 400)

```json
{
  "description": "The request parameter is invalid.",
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
  "description": "CBH instances not found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
