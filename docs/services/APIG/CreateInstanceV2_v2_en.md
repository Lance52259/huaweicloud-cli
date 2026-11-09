# CreateInstanceV2

This API is used to create a pay-per-use dedicated gateway.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --available_zone_ids.[N]
    optional    array<string>    body    AZs.
    
    An AZ is a physical region where resources use independent power supply and networks. AZs are physically isolated but interconnected through an internal network. To enhance application availability, create gateways in different AZs.
    
    To obtain AZ information, call the API used to query AZs.
  --bandwidth_charging_mode
    optional    string    body    Billing type of the public outbound access bandwidth. This parameter is required if public outbound access is enabled for the gateway.
    - bandwidth: billed by bandwidth
    - [traffic: billed by traffic](tag:hws_test)
  --bandwidth_size
    optional    integer    body    Outbound access bandwidth.
    
    This parameter is required if public outbound access is enabled for the gateway. After you configure the bandwidth for the gateway, users can access resources on public networks.
  --description
    optional    string    body    Gateway description. The value can contain up to 255 characters except > and <.
  --eip_id
    optional    string    body    EIP ID.
    
    This parameter is required if public access is enabled for the gateway and loadbalancer_provider is set to lvs. After you bind an EIP to the gateway, users can access APIs in the gateway from public networks using the EIP.
    
    To obtain an EIP ID, log in to the VPC console, and choose "Elastic IP and Bandwidth" > "EIPs" in the navigation pane. Click the name of the target EIP, and view the EIP ID on the displayed page.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. This parameter is required for an enterprise account.
    
    To obtain the value:
    - Method 1: Log in to the Enterprise Project Management page, click the name of the target enterprise project, and view the project ID on the displayed page.
    - Method 2: Call the corresponding project management API. For details, see section "Querying the Enterprise Project List" in the Enterprise Management API Reference.
  --ingress_bandwidth_charging_mode
    optional    string    body    Billing type of the public inbound access bandwidth. This parameter is required if public inbound access is enabled for the gateway and loadbalancer_provider is set to elb.
    - bandwidth: billed by bandwidth
    - [traffic: billed by traffic](tag:hws_test)
  --ingress_bandwidth_size
    optional    integer    body    Public inbound access bandwidth.
    
    This parameter is required if public inbound access is enabled for the gateway and loadbalancer_provider is set to elb. After you bind an EIP to the gateway, users can access APIs in the gateway from public networks using the EIP.
  --instance_id
    optional    string    body    Gateway ID, which will be automatically generated if you do not specify this parameter.
  --instance_name
    optional    string    body    Gateway name.
    
    Enter 3 to 64 characters, starting with a letter. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --ipv6_enable
    optional    boolean    body    Indicates whether public access with an IPv6 address is supported.
    
    Currently, IPv6 addresses are supported only in certain regions.
  --loadbalancer_provider
    optional    string    body    Type of the load balancer used by the gateway.
    - This field is discarded. Whether to use ELB or LVS is determined by the region of your gateway. For details, see section "Notes and Constraints" in the API Gateway Service Overview.
    - lvs: Linux VM
    - elb: Elastic Load Balancer (available only in certain regions)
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
  --spec_id
    optional    string    body    Gateway edition. Options:
    - BASIC
    - PROFESSIONAL
    - ENTERPRISE
    - PLATINUM
    - BASIC_IPV6
    - PROFESSIONAL_IPV6
    - ENTERPRISE_IPV6
    - PLATINUM_IPV6
    - PLATINUM_X2
    - PLATINUM_X3
    - PLATINUM_X4
    - PLATINUM_X5
    - PLATINUM_X6
    - PLATINUM_X7
    - PLATINUM_X8
    
    Platinum 2–8 are available only in certain regions.
  --subnet_id
    optional    string    body    Network ID of the subnet.
    
    To obtain the value:
    - Method 1: Log in to the VPC console and click the target subnet on the **Subnets** page. You can view the network ID on the displayed page.
    - Method 2: Call the corresponding VPC API. For details, see section "Querying Subnets" in the VPC API Reference.
  --tags.[N].key
    optional    string    body    Key.
    
    Include UTF-8 letters, digits, spaces, or special characters (_.:=+-@).
    
    Do not start with \_sys\_ because it is a system label.
  --tags.[N].value
    optional    string    body    Value.
    
    You can enter letters, digits, and spaces or other special characters (_.:/=+-@) in UTF-8 format.
  --vpc_id
    optional    string    body    VPC ID.
    
    To obtain the value:
      - Method 1: Log in to the VPC console and view the VPC ID in the VPC details.
      - Method 2: Call the corresponding VPC API. For details, see section "Querying VPCs" in the VPC API Reference.
  --vpcep_service_name
    optional    string    body    Name of a VPC endpoint service.
    
    
    
    It can contain max. 16 characters, including letters, digits, hyphens (-), and underscores.
    
    
    
    If this parameter is not specified, the system automatically generates a name in the "{region}.apig.{service_id}" format.
    
    If this parameter is specified, the system automatically generates a name in the "{region}.{vpcep_service_name}.{service_id}" format.
    
    After the gateway is created, you can modify this name on the Gateways > VPC Endpoints page.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG CreateInstanceV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG CreateInstanceV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "available_zone_ids": [
      {}
    ],
    "bandwidth_charging_mode": "bandwidth",
    "bandwidth_size": 0,
    "description": "string",
    "eip_id": "41f961ab-2bdd-4ca7-9b59-cfc4fcef10c9",
    "enterprise_project_id": "string",
    "ingress_bandwidth_charging_mode": "bandwidth",
    "ingress_bandwidth_size": 0,
    "instance_id": "string",
    "instance_name": "string",
    "ipv6_enable": true,
    "loadbalancer_provider": "elb",
    "maintain_begin": "string",
    "maintain_end": "string",
    "security_group_id": "4b95a790-5cfc-463d-8de5-42199e55371c",
    "spec_id": "BASIC",
    "subnet_id": "a3bd29e4-d5bc-414c-a79a-1f35ee4ead88",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "vpc_id": "0402ea19-5457-4032-9d1b-eb48b98f6c66",
    "vpcep_service_name": "apig_vpcep1"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG CreateInstanceV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  instance_id
    string    Gateway ID.
  job_id
    string    Task ID.
  message
    string    Information about the gateway creation task.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "instance_id": "6a7d71827fd54572b1f31aa9548fcc81",
  "job_id": "JOB-edbac2355fb7433e98f173ea2e452e2d",
  "message": "JOB_ASSIGNED_FOR_PROVISIONING_0003I:The job JOB-bdb370eb6f4c4c73b61b95a9da38beb5 has been assigned to the instance 6a7d71827fd54572b1f31aa9548fcc81 for running provisioning."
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
  "error_code": "APIC.7301",
  "error_msg": "Instance spec not found"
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
