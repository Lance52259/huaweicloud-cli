# UpdateInstanceV2

This API is used to update a dedicated gateway.

- Service: APIG (APIG)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --InstanceModReq
    required    object    body    -
  --description
    optional    string    body    Gateway description. The value can contain up to 255 characters except > and <.
  --instance_name
    optional    string    body    Gateway name.
    
    Enter 3 to 64 characters, starting with a letter. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --maintain_begin
    optional    string    body    Start time of the maintenance time window. It must be in the format "xx:00:00". The value of xx can be 02, 06, 10, 14, 18, or 22.
    
    During the maintenance time period, O&M personnel perform maintenance on the gateway. During this period, services can still be used, but occasionally there may be temporary interruptions. Scheduled maintenance occurs infrequently (typically once every several months).
  --maintain_end
    optional    string    body    End time of the maintenance time window. It must be in the format "xx:00:00". There is a 4-hour difference between the start time and end time.
    
    During the maintenance time period, O&M personnel perform maintenance on the gateway. During this period, services can still be used, but occasionally there may be temporary interruptions. Scheduled maintenance occurs infrequently (typically once every several months).
  --security_group_id
    optional    string    body    Security group to which the gateway belongs.
    
    To obtain the value:
    - Method 1: Log in to the VPC console and view the security group ID on the security group details page.
    - Method 2: Call the corresponding VPC API. For details, see section "Querying Security Groups" in the VPC API Reference.
  --vpcep_service_name
    optional    string    body    Name of a VPC endpoint service.
    
    
    
    It can contain max. 16 characters, including letters, digits, hyphens (-), and underscores.
    
    
    
    If this parameter is not specified, the system automatically generates a name in the "{region}.{service_id}" format.
    
    If this parameter is specified, the system automatically generates a name in the "{region}.{vpcep_service_name}.{service_id}" format.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG UpdateInstanceV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG UpdateInstanceV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "InstanceModReq": "value",
    "description": "value",
    "instance_name": "value",
    "maintain_begin": "value",
    "maintain_end": "value",
    "security_group_id": "value",
    "vpcep_service_name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG UpdateInstanceV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "available_zone_ids": "[xx-xxx-7a, xx-xxx-7b]",
  "bandwidth_size": 5,
  "description": "test create instance",
  "enable_fullstack_ipv6": true,
  "enterprise_project_id": "0",
  "instance_name": "apig-demo",
  "maintain_begin": "22:00:00",
  "maintain_end": "02:00:00",
  "security_group_id": "36d0ec18-bd10-4da7-86f3-ad7a5ddc55d7",
  "spec": "PROFESSIONAL",
  "subnet_id": "a938121c-11c4-4c91-b983-bc9acd347bb5",
  "unreliable_ips": [
    "192.xx.xxx.xxx"
  ],
  "vpc_id": "0957108c-257c-4ce0-9e93-527d279ce763"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIC.7211",
  "error_msg": "Parameter value does not match the rules, parameter name[maintainBegin]"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIC.7302",
  "error_msg": "Instance not found"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIC.9000",
  "error_msg": "Failed to request internal service"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
