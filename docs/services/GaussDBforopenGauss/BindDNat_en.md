# BindDNat

This API is used to bind or unbind a NAT gateway to or from a node within an instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/dnat`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --action
    required    string    body    **Definition**:
    DR action.
    **Constraints**:
    N/A
    **Range**:
    dr_stream_switchover_to_postcheck: Check after a primary/standby switchover in streaming DR  dr_stream_switchover_auto_recovery: Processing after a primary/standby switchover in streaming DR  dr_stream_switchover_auto_recovery_result: Post-processing result of a primary/standby switchover in streaming DR  dr_stream_switchover: Primary/Standby switchover in streaming DR started  dr_stream_switchover_result: Primary/Standby switchover in streaming DR completed  dr_stream_failover: Standby instance promotion in streaming DR started  dr_stream_failover_result: Standby instance promotion in streaming DR completed  dr_stream_restore: Streaming DR relationship re-establishment started  dr_stream_restore_result: Streaming DR relationship re-establishment completed
    **Default Value**:
    N/A
  --node_id
    required    string    body    **Definition**:
    Node ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --external_service_port
    optional    integer    body    **Definition**:
    Port used to provide services to external systems. You can connect to the DB instance using the EIP and this port number.
    **Constraints**:
    This parameter is mandatory when action is set to BIND.
    **Range**:
    0–65535
    **Default Value**:
    N/A
  --nat_gateway_id
    optional    string    body    **Definition**:
    ID of the public NAT gateway.  For details about how to obtain the ID, see [Querying Public NAT Gateways](https://support.huaweicloud.com/intl/en-us/api-natgateway/ListNatGateways.html).
    **Constraints**:
    This parameter is mandatory when action is set to BIND.  The VPC and subnet of the NAT gateway must match those of the GaussDB instance.
    **Range**:
    The value is in UUID format.
    **Default Value**:
    N/A
  --public_ip_id
    optional    string    body    **Definition**:
    EIP ID.  Obtain the value of the response parameter id by referring to [Querying EIPs](https://support.huaweicloud.com/intl/en-us/api-eip/eip_api_0003.html).
    **Constraints**:
    N/A
    **Range**:
    The value is in UUID format.
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss BindDNat --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss BindDNat --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "BIND",
    "external_service_port": 3333,
    "nat_gateway_id": "7c914319-2a44-4b43-b121-40d066c5e04d",
    "node_id": "7c914319-2a44-4b43-b121-40d066c5e04dno14",
    "public_ip_id": "7c914319-2a44-4b43-b121-40d066c5e04d"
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
hcloud GaussDBforopenGauss BindDNat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
