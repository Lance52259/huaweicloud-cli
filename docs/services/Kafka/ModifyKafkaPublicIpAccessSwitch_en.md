# ModifyKafkaPublicIpAccessSwitch

This API is used to enable or disable public access to a Kafka instance.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v1/{{project_id}}/instances/{{instance_id}}/public-boundwidth`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --eip_address
    optional    string    body    **Definition**
    EIP.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --public_boundwidth
    optional    integer    body    **Definition**
    Public network bandwidth.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --publicip_id
    optional    string    body    **Definition**
    Public IP address ID. [To obtain the EIP ID, call the API for querying the EIP list by referring to [[Elastic IP API Reference](https://support.huaweicloud.com/api-eip/ListPublicipsV3.html)](tag:hws)[[Elastic IP API Reference](https://support.huaweicloud.com/intl/en-us/api-eip/ListPublicipsV3.html)](tag:hws_hk)[[Elastic IP API Reference](https://support.huaweicloud.com/eu/api-eip/ListPublicipsV3.html)](tag:hws_eu)[*Elastic IP API Reference*](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,srg,dt,ocb,hws_ocb,hcs,fcs).](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,srg,dt,ocb,hws_ocb,hcs,fcs,hws,hws_hk,hws_eu)
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud Kafka ModifyKafkaPublicIpAccessSwitch --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ModifyKafkaPublicIpAccessSwitch --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "eip_address": "value",
    "public_boundwidth": 1,
    "publicip_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka ModifyKafkaPublicIpAccessSwitch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
