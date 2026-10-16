# ResizeInstance

This API is used to modify specifications of a DCS instance in the **Running** state.

- Service: DCS (DCS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/resize`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --new_capacity
    required    integer    body    New memory size of the DCS instance, in GB.
     The value can be **4**, **8**, **16**, **32**, or **64**.
     The value must be supported by the current flavor.
  --spec_code
    required    string    body    Flavor after the modification. The query method is as follows:
    
     - Method 1: Read the Service Overview document (https://support.huaweicloud.com/en-us/productdesc-dcs/dcs-pd-0522002.html).
     - Method 2: Log in to the DCS console, click **Buy DCS Instance**, and check the instance flavor.
     - Method 3: Call the API used to query product flavors (https://support.huaweicloud.com/en-us/api-dcs/ListFlavors.html).
  --available_zones.[N]
    optional    array<string>    body    Code of the AZ where each replica is in. This parameter is mandatory when you add replicas to a master/standby DCS Redis 4.0 or 5.0 instance. Before specifying an AZ, ensure that there are available resources in it.
    
     For details, see [Querying AZs] (https://support.huaweicloud.com/en-us/api-dcs/ListAvailableZones.html).
  --bss_param.is_auto_pay
    optional    string    body    Whether fees are deducted automatically from the account balance. Non-automatic payment is used by default.
    
     The value can be:
     -**true**: Fees are automatically deducted from the account balance.
     - **false**: The order must be paid manually. This is the default value.
    
     Constraints:
     If this parameter is set to **true**, fees will be automatically deleted from the account balance. To use cash coupons, set this parameter to **false** and go to the Billing Center to make the payment.
    
     **If this parameter is set to **false**, the instance enters the **Payment in progress** state after being created. You must go to **Billing Center** > **Orders** to pay for the order. Otherwise, the order is always pending payment and the instance creation is not considered successful.
  --change_type
    optional    string    body    Modification type. Mandatory when the number of replicas of a master/standby DCS Redis 4.0 or 5.0 instance is modified.
     - **createReplication**: adding replicas
     - **deleteReplication**: deleting replicas
  --execute_immediately
    optional    boolean    body    Whether to change immediately. The default value is true.
    - true: Change immediately
    - false: Changes can be made within the maintenance time window. Currently, only some scenarios can be changed within the maintainable time window. Please refer to [[change Specification]( https://support.huaweicloud.com/usermanual-dcs/dcs-ug-0713006.html )](tag: HC) [change Specification]( https://support.huaweicloud.com/intl/zh-cn/usermanual-dcs/dcs-ug-0713006.html )](tag:hk)
  --node_list.[N]
    optional    array<string>    body    ID of the replica to delete. This parameter is mandatory when you delete replicas of a master/standby DCS Redis 4.0 or 5.0 instance. Currently, only one replica can be deleted at a time.
    
     For details, see [Querying Details of Shards and Replicas ] (https://support.huaweicloud.com/en-us/api-dcs/ListGroupReplicationInfo.html).
  --reserved_ip.[N]
    optional    array<string>    body    IP addresses to retain. Mandatory during cluster scale-in. If this parameter is not set, the system randomly deletes unnecessary shards.
```

## Examples

1. Run `hcloud DCS ResizeInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS ResizeInstance --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "available_zones": [
      {}
    ],
    "bss_param": {
      "is_auto_pay": "value"
    },
    "change_type": "value",
    "execute_immediately": true,
    "new_capacity": 1,
    "node_list": [
      {}
    ],
    "reserved_ip": [
      {}
    ],
    "spec_code": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DCS ResizeInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
