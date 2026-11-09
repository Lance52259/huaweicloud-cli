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
    "description": "string",
    "instance_name": "string",
    "maintain_begin": "string",
    "maintain_end": "string",
    "security_group_id": "4b95a790-5cfc-463d-8de5-42199e55371c",
    "vpcep_service_name": "apig_vpcep1"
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

Successful response (HTTP 200) fields:

```text
  cbc_metadata
    string    [Yearly/Monthly order ID.](tag:hws,ctc)[This parameter is not used currently.](tag:hws_hk,cmcc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,srg,ax)
  cbc_operation_locks.[N].lock_scene
    string    Restriction scenarios:
    - TO_PERIOD_LOCK: [Changing the billing mode from pay-per-use to yearly/monthly. In this scenario, deleting resources, changing specifications, and changing from pay-per-use to yearly/monthly are not allowed](tag:hws,ctc)[This parameter is not supported currently.](tag:hws_hk,cmcc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,srg,ax)
    - SPEC_CHG_LOCK: [Changing specifications of the yearly/monthly billing mode. In this scenario, deleting resources and changing specifications are not allowed.](tag:hws,ctc)[This parameter is not supported currently.](tag:hws_hk,cmcc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,srg,ax)
  cbc_operation_locks.[N].lock_source_id
    string    ID of the object that initiates the restriction
  charging_mode
    integer    Billing mode of the gateway.
    - 0: pay-per-use
    - 1: [yearly/monthly](tag:hws,ctc)[This parameter is not used currently.](tag:hws_hk,cmcc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,srg,ax)
  create_time
    integer    Time when the gateway is created. The time is in the Unix timestamp format.
  eip_address
    string    EIP bound to the gateway.
  enterprise_project_id
    string    Enterprise project ID. This parameter is required for an enterprise account.
  id
    string    Gateway ID.
  instance_name
    string    Gateway name.
  instance_status
    integer    Instance status ID:
    - 1: Creating
    - 2: Created successfully
    - 3: Creation failed
    - 4: Initializing
    - 5: Registering
    - 6: Running
    - 7: Initialization failed
    - 8: Registration failed
    - 10: Installing
    - 11: Installation failed
    - 12: Upgrading
    - 13: Upgrade failed
    - 20: Rolling back
    - 21: Rolled back
    - 22: Rollback failed
    - 23: Deleting
    - 24: Deletion failed
    - 25: Deregistering
    - 26: Deregistration failed
    - 27: Creation timed out
    - 28: Initialization timed out
    - 29: Registration timed out
    - 30: Installation timed out
    - 31: Upgrade timed out
    - 32: Rollback timed out
    - 33: Deletion timed out
    - 34: Deregistration timed out
    - 35: Starting
    - 36: Freezing
    - 37: Frozen
    - 38: Restarting
    - 39: Restart failed
    - 40: Abnormal
    - 41: Restart timed out
    - 42: Changing specification
    - 43: Specification change failed
    - 44: Specification change timed out
  loadbalancer_provider
    string    Type of the load balancer used by the gateway.
    - LVS
    - ELB (available only in certain regions)
  project_id
    string    ID of the tenant to which the gateway belongs.
  spec
    string    Gateway edition.
    - BASIC
    - PROFESSIONAL
    - ENTERPRISE
    - PLATINUM
    - BASIC_IPV6
    - PROFESSIONAL_IPV6
    - ENTERPRISE_IPV6
    - PLATINUM_IPV6
  status
    string    Instance status:
    - Creating: The instance is being created.
    - CreateSuccess: The instance is created successfully.
    - CreateFail: The instance fails to be created.
    - Initing: The instance is being initialized.
    - Registering: The instance is being registered.
    - Running: The instance is running.
    - InitingFailed: The instance fails to be initialized.
    - RegisterFailed: The instance fails to be registered.
    - Installing: The instance is being installed.
    - InstallFailed: The instance fails to be installed.
    - Updating: The instance is being upgraded.
    - UpdateFailed: The instance fails to be upgraded.
    - Rollbacking: The instance is being rolled back.
    - RollbackSuccess: The instance is rolled back successfully.
    - RollbackFailed: The instance fails to be rolled back.
    - Deleting: The instance is being deleted.
    - DeleteFailed: The instance fails to be deleted.
    - Unregistering: The instance is being deregistered.
    - UnRegisterFailed: The instance fails to be deregistered.
    - CreateTimeout: Creation of the instance times out.
    - InitTimeout: Initialization of the instance times out.
    - RegisterTimeout: Registration of the instance times out.
    - InstallTimeout: Installation of the instance times out.
    - UpdateTimeout: Upgrading of the instance times out.
    - RollbackTimeout: Rollback of the instance times out.
    - DeleteTimeout: Deletion of the instance times out.
    - UnregisterTimeout: Deregistration of the instance times out.
    - Starting: The instance is being started.
    - Freezing: The instance is being frozen.
    - Frozen: The instance is frozen.
    - Restarting: The instance is being restarted.
    - RestartFail: The instance fails to be restarted.
    - Unhealthy: The instance is abnormal.
    - RestartTimeout: Restart of the instance times out.
    - Resizing: The instance specification is changing.
    - ResizeFailed: The instance specification fails to be changed.
    - ResizeTimeout: The instance specification change times out.
  type
    string    Gateway type.
    
    The default value is apig.
  available_zone_ids
    string    AZ.
  bandwidth_charging_mode
    string    Billing mode of the public outbound access bandwidth.
  bandwidth_size
    integer    Outbound access bandwidth.
  description
    string    Description about the gateway.
  eip_ipv6_address
    string    EIP (IPv6).
    
    Currently, IPv6 addresses are supported only in certain regions.
  enable_fullstack_ipv6
    boolean    Whether the gateway supports full-format IPv6.
    - true: The gateway supports IPv6 for both inbound and outbound access.
    - false: Not supported. The gateway supports IPv6 only for inbound access.
  endpoint_service.created_at
    string    Creation time.
  endpoint_service.service_name
    string    VPC endpoint service name.
  endpoint_services.[N].created_at
    string    Creation time.
  endpoint_services.[N].service_name
    string    VPC endpoint service name.
  ingress_bandwidth_charging_mode
    string    Billing mode of the public inbound access bandwidth.
  ingress_ip
    string    VPC ingress address.
  ingress_ip_v6
    string    VPC access address (IPv6).
  instance_version
    string    Gateway version.
  is_releasable
    boolean    Whether the gateway can be released.
    - true: The gateway can be released.
    - false: The gateway cannot be released.
  listeners
    object    Listener information.
    
    Currently, this parameter is not supported.
  maintain_begin
    string    Start time of the maintenance time window. It must be in the format "xx:00:00". The value of xx can be 02, 06, 10, 14, 18, or 22.
    
    During the maintenance time period, the O&M personnel can perform maintenance operations on the gateway. During maintenance, services can still be used, but occasionally there may be temporary service interruptions. Scheduled maintenance occurs infrequently (typically once every several months).
  maintain_end
    string    End time of the maintenance time window. It must be in the format "xx:00:00". There is a 4-hour difference between the start time and end time.
    
    During the maintenance time period, the O&M personnel can perform maintenance operations on the gateway. During maintenance, services can still be used, but occasionally there may be temporary service interruptions. Scheduled maintenance occurs infrequently (typically once every several months).
  nat_eip_address
    string    IP address for public outbound access.
  nat_eip_ipv6_cidr
    string    Public egress address (IPv6).
    
    Currently, IPv6 addresses are supported only in certain regions.
  node_ips.livedata.[N]
    array<string>    LiveData node IP addresses.
  node_ips.shubao.[N]
    array<string>    Shubao node IP addresses.
  node_ipv6_ips.livedata.[N]
    array<string>    LiveData node IP addresses.
  node_ipv6_ips.shubao.[N]
    array<string>    Shubao node IP addresses.
  privateips.[N].bandwidth_size
    integer    Bandwidth.
  privateips.[N].ip_address
    string    IP address.
  privateips.[N].ipv6_address
    string    IPv6 address.
  public_ipv6_ips.[N]
    array<string>    IPV6 address for public outbound access.
  publicips.[N].bandwidth_size
    integer    Bandwidth.
  publicips.[N].ip_address
    string    IP address.
  publicips.[N].ipv6_address
    string    IPv6 address.
  roma_eip_address
    string    ROMA EIP.
    
    Currently, this parameter is not supported.
  security_group_id
    string    Security group to which the gateway belongs.
    
    To obtain the value:
    - Method 1: Log in to the VPC console and view the security group ID on the security group details page.
    - Method 2: Call the corresponding VPC API. For details, see section "Querying Security Groups" in the VPC API Reference.
  subnet_id
    string    Network ID of the subnet.
    
    To obtain the value:
    - Method 1: Log in to the VPC console and click the target subnet on the **Subnets** page. You can view the network ID on the displayed page.
    - Method 2: Call the corresponding VPC API. For details, see section "Querying Subnets" in the VPC API Reference.
  supported_features.[N]
    array<string>    Supported features.
  unreliable_ips.[N]
    array<string>    List of unreliable gateway inbound access IP addresses, to which the subdomain name of the group is not CNAMEd. The DEFAULT group cannot be accessed directly using the IP address in this list.
  user_id
    string    ID of the account to which the gateway belongs.
  virsubnet_id
    string    Subnet network ID.
    
    Currently, this parameter is not supported.
  vpc_id
    string    VPC ID.
    
    To obtain the value:
      - Method 1: Log in to the VPC console and view the VPC ID in the VPC details.
      - Method 2: Call the corresponding VPC API. For details, see section "Querying VPCs" in the VPC API Reference.
```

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
