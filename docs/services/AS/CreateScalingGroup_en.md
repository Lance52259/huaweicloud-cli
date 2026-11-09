# CreateScalingGroup

An AS group consists of a collection of instances that apply to the same scenario. It is the basis for enabling or disabling AS policies and performing scaling actions. An AS group specifies parameters, such as the maximum number of instances, expected number of instances, minimum number of instances, VPC, subnet, and load balancing.Each user can create a maximum of 10 AS groups by default.If ELB is configured, AS automatically binds or unbinds a load balancer to or from an instance when the instance is added or removed from the AS group.If an AS group uses ELB health check, the listening ports on the load balancers must be enabled for the instances in the AS group. Enable the listening ports in security groups.

- Service: AS (AS)
- API Version: v1
- Request: `POST /autoscaling-api/v1/{{project_id}}/scaling_group`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --networks.[N].id
    required    string    body    Specifies the subnet ID.
  --scaling_configuration_id
    required    string    body    Specifies the AS configuration ID, which can be obtained using the API for querying AS configurations.
  --scaling_group_name
    required    string    body    Specifies the AS group name. The name contains only letters, digits, underscores (_), and hyphens (-), and cannot exceed 64 characters.
  --vpc_id
    required    string    body    Specifies the VPC ID, which can be obtained using the API for querying VPCs. For details, see "Querying VPCs" in Virtual Private Network API Reference.
  --available_zones.[N]
    optional    array<string>    body    Specifies the AZ information. The instances added in a scaling action will be created in a specified AZ. If you do not specify an AZ, the system automatically specifies one.
  --cool_down_time
    optional    integer    body    Specifies the cooldown period (in seconds). The value ranges from 0 to 86400 and is 300 by default.After a scaling action is triggered, the system starts the cooldown period. During the cooldown period, scaling actions triggered by alarms will be denied. Scheduled, periodic, and manual scaling actions are not affected.
  --delete_publicip
    optional    boolean    body    Specifies whether to delete the EIP bound to the ECS when deleting the ECS. The value can be true or false. The default value is false.true: deletes the EIP bound to the ECS when deleting the ECS. If the EIP is billed on a yearly/monthly basis, it will not be deleted when the ECS is deleted.false: only unbinds the EIP bound to the ECS when deleting the ECS.
  --delete_volume
    optional    boolean    body    Specifies whether to delete the data disks attached to the ECS when deleting the ECS. The value can be true or false. The default value is false.true: deletes the data disks attached to the ECS when deleting the ECS. If the data disks are billed a yearly/monthly basis, they will not be deleted when the ECS is deleted.false: only detaches the data disks attached to the ECS when deleting the ECS.
  --description
    optional    string    body    Specifies the description of the AS group. The value can contain 1 to 256 characters.
  --desire_instance_number
    optional    integer    body    Specifies the expected number of instances. The default value is the minimum number of instances.The value ranges from the minimum number of instances to the maximum number of instances.
  --enterprise_project_id
    optional    string    body    Specifies the enterprise project ID, which is used to specify the enterprise project to which the AS group belongs.If the value is 0 or left blank, the AS group belongs to the default enterprise project.If the value is a UUID, the AS group belongs to the enterprise project corresponding to the UUID.. For how to obtain an enterprise project ID, see Querying Enterprise Projects(https://support.huaweicloud.com/intl/en-us/api-em/en-us_topic_0121230880.html).If an enterprise project is configured for an AS group, ECSs created in this AS group also belong to this enterprise project. Otherwise, the default enterprise project will be used.NOTE:For details about enterprise project features, see Enterprise Project Management User Guide(https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0131965280.html).
  --health_periodic_audit_grace_period
    optional    integer    body    Specifies the grace period for instance health check. The unit is second and the value ranges from 0 to 86400. The default value is 600.The health check grace period starts after an instance is added to an AS group and is enabled. The AS group will start checking the instance status only after the grace period ends.This parameter is valid only when the instance health check method of the AS group is ELB_AUDIT.
  --health_periodic_audit_method
    optional    string    body    Specifies the health check method for instances in the AS group. The health check methods include ELB_AUDIT and NOVA_AUDIT. When load balancing is configured for an AS group, the default value is ELB_AUDIT. Otherwise, the default value is NOVA_AUDIT.ELB_AUDIT: indicates the ELB health check, which takes effect in an AS group with a listener.NOVA_AUDIT: indicates the ECS instance health check, which is the health check method delivered with AS.
  --health_periodic_audit_time
    optional    integer    body    Specifies the instance health check period. The value can be 1, 5, 15, 60, or 180 in the unit of minutes. If this parameter is not specified, the default value is 5.If the value is set to 0, health check is performed every 10 seconds.
  --iam_agency_name
    optional    string    body    Specifies the agency name, in 1 to 64 characters.
    
    iam_agency_name is not transferred if it is set to null.
    iam_agency_name is transferred if it is left blank or has a value.
  --instance_terminate_policy
    optional    string    body    Specifies the instance removal policy.OLD_CONFIG_OLD_INSTANCE (default): The earlier-created instances based on the earlier-created AS configurations are removed first.OLD_CONFIG_NEW_INSTANCE: The later-created instances based on the earlier-created AS configurations are removed first.OLD_INSTANCE: The earlier-created instances are removed first.NEW_INSTANCE: The later-created instances are removed first.
  --lb_listener_id
    optional    string    body    Specifies the ID of a classic load balancer listener. You can bind up to six load balancer listeners. Separate listener IDs with commas (,). For details about how to obtain the listener ID, see Querying Load Balancers.This parameter is alternative to lbaas_listeners.
  --lbaas_listeners.[N].pool_id
    optional    string    body    Specifies the backend ECS group ID.
  --lbaas_listeners.[N].protocol_port
    optional    integer    body    Specifies the backend protocol ID, which is the port on which a backend ECS listens for traffic. The port ID ranges from 1 to 65535.
  --lbaas_listeners.[N].protocol_version
    optional    string    body    Specifies ip protocol version.
  --lbaas_listeners.[N].weight
    optional    integer    body    Specifies the weight, which determines the portion of requests a backend ECS processes when being compared to other backend ECSs added to the same listener. The value of this parameter ranges from 0 to 100.
  --max_instance_number
    optional    integer    body    Specifies the maximum number of instances. The default value is 0.
  --min_instance_number
    optional    integer    body    Specifies the minimum number of instances. The default value is 0.
  --multi_az_priority_policy
    optional    string    body    Specifies the priority policy used to select target AZs when adjusting the number of instances in an AS group.EQUILIBRIUM_DISTRIBUTE (default): When adjusting the number of instances, ensure that instances in each AZ in the available_zones list is evenly distributed. If instances cannot be added in the target AZ, select another AZ based on the PICK_FIRST policy.PICK_FIRST: When adjusting the number of instances, target AZs are determined in the order in the available_zones list.
  --networks.[N].allowed_address_pairs.[N].ip_address
    optional    string    body    Specifies whether to allow the system to check the source and destination addresses.This function is enabled by default. This parameter cannot be left empty.To disable this function, set the value to 1.1.1.1/0.To enable this function, set a value other than 1.1.1.1/0.
  --networks.[N].ipv6_bandwidth.id
    optional    string    body    Specifies the ID of the shared bandwidth of an IPv6 address.
  --networks.[N].ipv6_enable
    optional    boolean    body    Specifies whether to support IPv6 addresses.true: indicates that the NIC supports IPv6 addresses.false: indicates that the NIC does not support IPv6 addresses. The default value is false.
  --notifications.[N]
    optional    array<string>    body    Specifies the notification mode.EMAIL refers to notification by email.This notification mode has been canceled. You are advised to configure the notification function for the AS group.
  --security_groups.[N].id
    optional    string    body    Specifies the security group ID.
  --tags.[N].key
    optional    string    body    Specifies the tag key. It contains a maximum of 36 Unicode characters. It cannot be left blank (This parameter is not verified in the search process.) A maximum of 10 keys are allowed and the key cannot be left blank or an empty string. Each key must be unique.
  --tags.[N].value
    optional    string    body    Specifies tag values. A value contains a maximum of 43 Unicode characters. A key contains a maximum of 10 values. Each value of the same key must be unique.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AS CreateScalingGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS CreateScalingGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "available_zones": [
      {}
    ],
    "cool_down_time": 0,
    "delete_publicip": true,
    "delete_volume": true,
    "description": "string",
    "desire_instance_number": 0,
    "enterprise_project_id": "string",
    "health_periodic_audit_grace_period": 0,
    "health_periodic_audit_method": "ELB_AUDIT",
    "health_periodic_audit_time": 0,
    "iam_agency_name": "string",
    "instance_terminate_policy": "OLD_CONFIG_OLD_INSTANCE",
    "lb_listener_id": "string",
    "lbaas_listeners": [
      {
        "pool_id": "string",
        "protocol_port": 0,
        "protocol_version": "IPV4",
        "weight": 0
      }
    ],
    "max_instance_number": 0,
    "min_instance_number": 0,
    "multi_az_priority_policy": "EQUILIBRIUM_DISTRIBUTE",
    "networks": [
      {
        "allowed_address_pairs": [
          {
            "ip_address": "string"
          }
        ],
        "id": "3cd35bca-5a10-416f-8994-f79169559870",
        "ipv6_bandwidth": {
          "id": "string"
        },
        "ipv6_enable": true
      }
    ],
    "notifications": [
      {}
    ],
    "scaling_configuration_id": "string",
    "scaling_group_name": "string",
    "security_groups": [
      {
        "id": "23b7b999-0a30-4b48-ae8f-ee201a88a6ab"
      }
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AS CreateScalingGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  scaling_group_id
    string    Specifies the AS group ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "scaling_group_id": "a8327883-6b07-4497-9c61-68d03ee193a1"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
