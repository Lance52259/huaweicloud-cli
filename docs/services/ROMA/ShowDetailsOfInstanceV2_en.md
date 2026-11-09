# ShowDetailsOfInstanceV2

Querying Details of a ROMA Connect Instance


- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud ROMA ShowDetailsOfInstanceV2 --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  cbc_metadata
    string    Yearly/Monthly subscription order ID.
  charging_mode
    integer    Billing mode of the instance.
     - 0: Pay per use
     - 1: Yearly/Monthly
  create_time
    integer    Time when the instance is created. The time is in the Unix timestamp format.
  eip_address
    string    EIP bound to the instance.
  enterprise_project_id
    string    Enterprise project ID. This parameter is required for an enterprise account.
  id
    string    Instance ID.
  instance_name
    string    Instance name.
  instance_status
    integer    Instance status value, expressed by a number.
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
     - 21: Rollback success
     - 22: Rollback failed
     - 23: Deleting
     - 24: Deletion failed
     - 25: Deregistering
     - 26: Deregistration failed
     - 27: Creation timeout
     - 28: Initialization timeout
     - 29: Registration timeout
     - 30: Installation timeout
     - 31: Upgrade timeout
     - 32: Rollback timeout
     - 33: Deletion timeout
     - 34: Deregistration timeout
     - 35: Starting
     - 36: Freezing
     - 37: Frozen
     - 38: Restarting
     - 39: Restart failed
     - 40: Instance exception
     - 41: Restart timeout
  project_id
    string    Project ID to which the instance belongs.
  spec
    string    Instance edition.
     - ROMA_BASIC
     - ROMA_PROFESSIONAL
     - ROMA_ENTERPRISE
     - ROMA_PLATINUM
     [- ROMA_BASIC_IPV6](tag:hcs)
     [- ROMA_PROFESSIONAL_IPV6](tag:hcs)
     [- ROMA_ENTERPRISE_IPV6](tag:hcs)
     [- ROMA_PLATINUM_IPV6"](tag:hcs)
  status
    string    Status of the instance:
     - Creating
     - CreateSuccess
     - CreateFail
     - Initing
     - Registering
     - Running
     - InitingFailed
     - RegisterFailed
     - Installing
     - InstallFailed
     - Updating
     - UpdateFailed
     - Rollbacking
     - RollbackSuccess
     - RollbackFailed
     - Deleting
     - DeleteFailed
     - Unregistering
     - UnRegisterFailed
     - CreateTimeout
     - InitTimeout
     - RegisterTimeout
     - InstallTimeout
     - UpdateTimeout
     - RollbackTimeout
     - DeleteTimeout
     - UnregisterTimeout
     - Starting
     - Freezing
     - Frozen
     - Restarting
     - RestartFail
     - Unhealthy
     - RestartTimeout
  type
    string    Instance type.
    
     This parameter is currently not supported.
  available_zone_ids
    string    AZ.
  bandwidth_size
    integer    Outbound access bandwidth.
  description
    string    Description about the instance.
  eip_ipv6_address
    string    EIP (IPv6).
    
     Currently, IPv6 addresses are supported only in certain regions.
  ingress_ip
    string    VPC ingress address.
  ingress_ip_v6
    string    Instance entry (IPv6).
    
     Currently, only some AZs in some regions support IPv6.
  instance_version
    string    Instance version.
  listeners.[N].backend.health_check.interval
    integer    Interval for detecting the backend, in seconds.
  listeners.[N].backend.health_check.port
    integer    Health check port.
  listeners.[N].backend.health_check.protocol
    string    Currently, LVS supports only TCP_CHECK.
  listeners.[N].backend.health_check.timeout
    integer    Timeout interval for detecting the backend, in seconds.
  listeners.[N].backend.health_check.unhealthy
    integer    The threshold for determining whether the backend is unhealthy. The number of consecutive detection failures is used as the threshold.
  listeners.[N].backend.ip.[N]
    array<string>    Backend host address list.
  listeners.[N].backend.port
    integer    Backend service port. If the port does not exist, use the listener port.
  listeners.[N].ip_version
    integer    IP protocol type for creating a load balancer.
  listeners.[N].name
    string    Listener name.
  listeners.[N].port
    integer    Port for the listener to provide services externally.
  maintain_begin
    string    Start time of the maintenance time window, in the format "xx:00:00". The value of xx can be 02, 06, 10, 14, 18, or 22. '
    
     During the maintenance time period, O&M personnel can perform maintenance operations on the gateway. During maintenance, services can still be used, but occasionally there may be temporary service interruptions. Scheduled maintenance occurs infrequently (typically once every several months). '
  maintain_end
    string    End time of the maintenance time window, in the format "xx:00:00". There is a 4-hour difference between the start time and end time.
    
     During the maintenance time period, O&M personnel can perform maintenance operations on the instance. During maintenance, services can still be used, but occasionally there may be temporary service interruptions. Scheduled maintenance occurs infrequently (typically once every several months).
  nat_eip_address
    string    IP address for public outbound access.
  nat_eip_ipv6_cidr
    string    Public egress address (IPv6).
    
     Currently, IPv6 addresses are supported only in certain regions.
  node_ips.livedata.[N]
    array<string>    IP address list of the LiveData component node of the custom backend service.
  node_ips.shubao.[N]
    array<string>    IP address list of the Shubao component node of API gateway.
  roma_eip_address
    string    ROMA EIP.
    
     This parameter is currently not supported.
  security_group_id
    string    Security group to which the instance belongs.
  subnet_id
    string    Subnet network ID.
  supported_features.[N]
    array<string>    Supported features.
  user_id
    string    ID of the account to which the instance belongs.
  virsubnet_id
    string    Subnet network ID.
    
     This parameter is currently not supported.
  vpc_id
    string    VPC ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "available_zone_ids": "[region01, region02]",
  "bandwidth_size": 5,
  "description": "test create instance",
  "eip_id": "41f961ab-2bdd-4ca7-9b59-cfc4fcef10c9",
  "enterprise_project_id": "0",
  "instance_name": "apig-demo",
  "maintain_begin": "22:00:00",
  "maintain_end": "02:00:00",
  "security_group_id": "36d0ec18-bd10-4da7-86f3-ad7a5ddc55d7",
  "spec_id": "PROFESSIONAL",
  "subnet_id": "a938121c-11c4-4c91-b983-bc9acd347bb5",
  "vpc_id": "0957108c-257c-4ce0-9e93-527d279ce763"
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
