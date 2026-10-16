# ShowScalingGroup

This API is used to query details about a specified AS group by group ID.

- Service: AS (AS)
- API Version: v1
- Request: `GET /autoscaling-api/v1/{{project_id}}/scaling_group/{{scaling_group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Specifies the AS group ID.
```

## Examples

```bash
hcloud AS ShowScalingGroup --cli-profile=profileName --project_id=value --scaling_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  scaling_group.scaling_group_name
    string    Specifies the name of the AS group.
  scaling_group.scaling_group_id
    string    Specifies the AS group ID.
  scaling_group.scaling_group_status
    string    Specifies the status of the AS group.
  scaling_group.scaling_configuration_id
    string    Specifies the AS configuration ID.
  scaling_group.scaling_configuration_name
    string    Specifies the AS configuration name.
  scaling_group.current_instance_number
    integer    Specifies the number of current instances in the AS group.
  scaling_group.desire_instance_number
    integer    Specifies the expected number of instances in the AS group.
  scaling_group.min_instance_number
    integer    Specifies the minimum number of instances in the AS group.
  scaling_group.max_instance_number
    integer    Specifies the maximum number of instances in the AS group.
  scaling_group.cool_down_time
    integer    Specifies the cooldown period (s).
  scaling_group.lb_listener_id
    string    Specifies the ID of a typical ELB listener. ELB listener IDs are separated using a comma (,).
  scaling_group.lbaas_listeners.[N].listener_id
    string    Specifies the listener ID.
  scaling_group.lbaas_listeners.[N].pool_id
    string    Specifies the backend ECS group ID.
  scaling_group.lbaas_listeners.[N].protocol_version
    string    Specifies ip protocol version.
  scaling_group.lbaas_listeners.[N].protocol_port
    integer    Specifies the backend protocol ID, which is the port on which a backend ECS listens for traffic.
  scaling_group.lbaas_listeners.[N].weight
    integer    Specifies the weight, which determines the portion of requests a backend ECS processes when being compared to other backend ECSs added to the same listener.
  scaling_group.available_zones.[N]
    array<string>    Specifies the AZ information.
  scaling_group.networks.[N].id
    string    Specifies the subnet ID.
  scaling_group.networks.[N].ipv6_enable
    boolean    Specifies whether to support IPv6 addresses. If this parameter is set to true, the NIC supports IPv6 addresses. The default value is false.
  scaling_group.networks.[N].ipv6_bandwidth.id
    string    Specifies the ID of the shared bandwidth of an IPv6 address.
  scaling_group.networks.[N].allowed_address_pairs.[N].ip_address
    string    Specifies whether to allow the system to check the source and destination addresses.This function is enabled by default. This parameter cannot be left empty.To disable this function, set the value to 1.1.1.1/0.To enable this function, set a value other than 1.1.1.1/0.
  scaling_group.security_groups.[N].id
    string    Specifies the security group ID.
  scaling_group.create_time
    string    Specifies the time when an AS group was created. The time format complies with UTC.
  scaling_group.vpc_id
    string    Specifies the ID of the VPC to which the AS group belongs.
  scaling_group.detail
    string    Specifies details about the AS group. If a scaling action fails, this parameter is used to record errors.
  scaling_group.is_scaling
    boolean    Specifies the scaling flag of the AS group.
  scaling_group.health_periodic_audit_method
    string    Specifies the health check method.
  scaling_group.health_periodic_audit_time
    integer    Specifies the health check interval.
  scaling_group.health_periodic_audit_grace_period
    integer    Specifies the grace period for health check.
  scaling_group.instance_terminate_policy
    string    Specifies the instance removal policy.
  scaling_group.notifications.[N]
    array<string>    Specifies the notification mode.EMAIL refers to notification by email.This notification mode has been canceled. You are advised to configure the notification function for the AS group. For details, see Notifications.(https://support.huaweicloud.com/intl/en-us/api-as/as_06_0800.html)
  scaling_group.delete_publicip
    boolean    Specifies whether to delete the EIP bound to the ECS when deleting the ECS.
  scaling_group.delete_volume
    boolean    Specifies whether to delete the data disks attached to the ECS when deleting the ECS.
  scaling_group.cloud_location_id
    string    This parameter is reserved.
  scaling_group.enterprise_project_id
    string    Specifies the enterprise project ID.
  scaling_group.activity_type
    string    Specifies the type of the AS action.
  scaling_group.multi_az_priority_policy
    string    Specifies the priority policy used to select target AZs when adjusting the number of instances in an AS group.
  scaling_group.iam_agency_name
    string    Specifies the agency name.
  scaling_group.description
    string    Specifies the description of the AS group.
  scaling_group.tags.[N].key
    string    Specifies the tag key. It contains a maximum of 36 Unicode characters. It cannot be left blank (This parameter is not verified in the search process.) A maximum of 10 keys are allowed and the key cannot be left blank or an empty string. Each key must be unique.
  scaling_group.tags.[N].value
    string    Specifies tag values. A value contains a maximum of 43 Unicode characters. A key contains a maximum of 10 values. Each value of the same key must be unique.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "scaling_group": {
    "avaiable_zones": [
      "XXXA",
      "XXXB"
    ],
    "cool_down_time": 300,
    "create_time": "2018-07-23T02:46:29Z",
    "current_instance_number": 0,
    "delete_publicip": false,
    "desire_instance_number": 1,
    "enterprise_project_id": "c92b1a5d-6f20-43f2-b1b7-7ce35e58e413",
    "health_periodic_audit_grace_period": 600,
    "health_periodic_audit_method": "ELB_AUDIT",
    "health_periodic_audit_time": 5,
    "instance_terminate_policy": "OLD_CONFIG_OLD_INSTANCE",
    "is_scaling": false,
    "max_instance_number": 500,
    "min_instance_number": 0,
    "multi_az_priority_policy": "PICK_FIRST",
    "networks": [
      {
        "allowed_address_pairs": [],
        "id": "a8327883-6b07-4497-9c61-68d03ee193a",
        "ipv6_bandwidth": {
          "id": "076ee2ff-f23e-4338-b8ac-1bc7278532d5"
        },
        "ipv6_enable": true
      }
    ],
    "scaling_configuration_id": "1d281494-6085-4579-b817-c1f813be835f",
    "scaling_configuration_name": "as-config-test",
    "scaling_group_id": "77a7a397-7d2f-4e79-9da9-6a35e2709150",
    "scaling_group_name": "as-group-test",
    "scaling_group_status": "INSERVICE",
    "security_groups": [
      {
        "id": "8a4b1d5b-0054-419f-84b1-5c8a59ebc829"
      }
    ],
    "tags": null,
    "vpc_id": "863ccae2-ee85-4d27-bc5b-3ba2a198a9e2"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
