# ListScalingGroups

This API is used to query AS groups based on search criteria. The results are displayed by page.Search criteria can be the AS group name, AS configuration ID, AS group status, start line number, and number of records.If no search criteria are specified, a maximum of 20 AS groups can be queried for a tenant by default.

- Service: AS (AS)
- API Version: v1
- Request: `GET /autoscaling-api/v1/{{project_id}}/scaling_group`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Specifies the enterprise project ID. If all_granted_eps is specified, AS groups in all enterprise projects you have permissions to are listed. For how to obtain an enterprise project ID, see Listing Enterprise Projects(https://support.huaweicloud.com/intl/en-us/api-em/en-us_topic_0121230880.html).NOTE:A Huawei Cloud account and its IAM users assigned with global permissions can view all the AS groups in the account.If an IAM user is assigned with permissions to more 100 enterprise projects, the user can only view the AS groups in the first 100 enterprise projects.
  --limit
    optional    integer    query    Specifies the number of query records. The default value is 20. The value ranges from 0 to 100.
  --scaling_configuration_id
    optional    string    query    Specifies the AS configuration ID, which can be obtained using the API for querying AS configurations. For details, see Querying AS Configurations.(https://support.huaweicloud.com/intl/en-us/api-as/as_06_0202.html)
  --scaling_group_name
    optional    string    query    Specifies the AS group name.
    
    Supports fuzzy search.
  --scaling_group_status
    optional    string    query    Specifies the AS group status. The options are as follows:
    
    INSERVICE: indicates that the AS group is functional.
    PAUSED: indicates that the AS group is paused.
    ERROR: indicates that the AS group malfunctions.
    DELETING: indicates that the AS group is being deleted.
  --start_number
    optional    integer    query    Specifies the start line number. The default value is 0. The minimum value is 0, and there is no limit on the maximum value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AS ListScalingGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS ListScalingGroups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "scaling_configuration_id": "value",
    "scaling_group_name": "value",
    "scaling_group_status": "value",
    "start_number": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AS ListScalingGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_number
    integer    Specifies the total number of query records.
  start_number
    integer    Specifies the start number of query records.
  limit
    integer    Specifies the number of query records.
  scaling_groups.[N].scaling_group_name
    string    Specifies the name of the AS group.
  scaling_groups.[N].scaling_group_id
    string    Specifies the AS group ID.
  scaling_groups.[N].scaling_group_status
    string    Specifies the status of the AS group.
  scaling_groups.[N].scaling_configuration_id
    string    Specifies the AS configuration ID.
  scaling_groups.[N].scaling_configuration_name
    string    Specifies the AS configuration name.
  scaling_groups.[N].current_instance_number
    integer    Specifies the number of current instances in the AS group.
  scaling_groups.[N].desire_instance_number
    integer    Specifies the expected number of instances in the AS group.
  scaling_groups.[N].min_instance_number
    integer    Specifies the minimum number of instances in the AS group.
  scaling_groups.[N].max_instance_number
    integer    Specifies the maximum number of instances in the AS group.
  scaling_groups.[N].cool_down_time
    integer    Specifies the cooldown period (s).
  scaling_groups.[N].lb_listener_id
    string    Specifies the ID of a typical ELB listener. ELB listener IDs are separated using a comma (,).
  scaling_groups.[N].lbaas_listeners.[N].listener_id
    string    Specifies the listener ID.
  scaling_groups.[N].lbaas_listeners.[N].pool_id
    string    Specifies the backend ECS group ID.
  scaling_groups.[N].lbaas_listeners.[N].protocol_version
    string    Specifies ip protocol version.
  scaling_groups.[N].lbaas_listeners.[N].protocol_port
    integer    Specifies the backend protocol ID, which is the port on which a backend ECS listens for traffic.
  scaling_groups.[N].lbaas_listeners.[N].weight
    integer    Specifies the weight, which determines the portion of requests a backend ECS processes when being compared to other backend ECSs added to the same listener.
  scaling_groups.[N].available_zones.[N]
    array<string>    Specifies the AZ information.
  scaling_groups.[N].networks.[N].id
    string    Specifies the subnet ID.
  scaling_groups.[N].networks.[N].ipv6_enable
    boolean    Specifies whether to support IPv6 addresses. If this parameter is set to true, the NIC supports IPv6 addresses. The default value is false.
  scaling_groups.[N].networks.[N].ipv6_bandwidth.id
    string    Specifies the ID of the shared bandwidth of an IPv6 address.
  scaling_groups.[N].networks.[N].allowed_address_pairs.[N].ip_address
    string    Specifies whether to allow the system to check the source and destination addresses.This function is enabled by default. This parameter cannot be left empty.To disable this function, set the value to 1.1.1.1/0.To enable this function, set a value other than 1.1.1.1/0.
  scaling_groups.[N].security_groups.[N].id
    string    Specifies the security group ID.
  scaling_groups.[N].create_time
    string    Specifies the time when an AS group was created. The time format complies with UTC.
  scaling_groups.[N].vpc_id
    string    Specifies the ID of the VPC to which the AS group belongs.
  scaling_groups.[N].detail
    string    Specifies details about the AS group. If a scaling action fails, this parameter is used to record errors.
  scaling_groups.[N].is_scaling
    boolean    Specifies the scaling flag of the AS group.
  scaling_groups.[N].health_periodic_audit_method
    string    Specifies the health check method.
  scaling_groups.[N].health_periodic_audit_time
    integer    Specifies the health check interval.
  scaling_groups.[N].health_periodic_audit_grace_period
    integer    Specifies the grace period for health check.
  scaling_groups.[N].instance_terminate_policy
    string    Specifies the instance removal policy.
  scaling_groups.[N].notifications.[N]
    array<string>    Specifies the notification mode.EMAIL refers to notification by email.This notification mode has been canceled. You are advised to configure the notification function for the AS group. For details, see Notifications.(https://support.huaweicloud.com/intl/en-us/api-as/as_06_0800.html)
  scaling_groups.[N].delete_publicip
    boolean    Specifies whether to delete the EIP bound to the ECS when deleting the ECS.
  scaling_groups.[N].delete_volume
    boolean    Specifies whether to delete the data disks attached to the ECS when deleting the ECS.
  scaling_groups.[N].cloud_location_id
    string    This parameter is reserved.
  scaling_groups.[N].enterprise_project_id
    string    Specifies the enterprise project ID.
  scaling_groups.[N].activity_type
    string    Specifies the type of the AS action.
  scaling_groups.[N].multi_az_priority_policy
    string    Specifies the priority policy used to select target AZs when adjusting the number of instances in an AS group.
  scaling_groups.[N].iam_agency_name
    string    Specifies the agency name.
  scaling_groups.[N].description
    string    Specifies the description of the AS group.
  scaling_groups.[N].tags.[N].key
    string    Specifies the tag key. It contains a maximum of 36 Unicode characters. It cannot be left blank (This parameter is not verified in the search process.) A maximum of 10 keys are allowed and the key cannot be left blank or an empty string. Each key must be unique.
  scaling_groups.[N].tags.[N].value
    string    Specifies tag values. A value contains a maximum of 43 Unicode characters. A key contains a maximum of 10 values. Each value of the same key must be unique.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 10,
  "scaling_groups": [
    {
      "available_zones": [
        "XXXA",
        "XXXB"
      ],
      "cool_down_time": 300,
      "create_time": "2021-04-14T03:09:18Z",
      "current_instance_number": 0,
      "delete_publicip": true,
      "delete_volume": true,
      "desire_instance_number": 0,
      "enterprise_project_id": "0",
      "health_periodic_audit_grace_period": 600,
      "health_periodic_audit_method": "NOVA_AUDIT",
      "health_periodic_audit_time": 5,
      "instance_terminate_policy": "OLD_CONFIG_OLD_INSTANCE",
      "is_scaling": false,
      "lbaas_listeners": [],
      "max_instance_number": 1,
      "min_instance_number": 0,
      "multi_az_priority_policy": "EQUILIBRIUM_DISTRIBUTE",
      "networks": [
        {
          "allowed_address_pairs": [],
          "id": "c1a2fdf3-7d65-46bd-a967-039cdea0abd2",
          "ipv6_enable": false
        }
      ],
      "scaling_configuration_id": "57da4923-6067-4952-bedd-f70744332be8",
      "scaling_configuration_name": "as-config-3565",
      "scaling_group_id": "7d03f471-779e-46b7-a4cd-9601e639e08a",
      "scaling_group_name": "as-group-dd48",
      "scaling_group_status": "INSERVICE",
      "security_groups": [],
      "tags": null,
      "vpc_id": "0f9c6ff3-84b9-4f65-be8a-00d6f22572d1"
    }
  ],
  "start_number": 0,
  "total_number": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
