# UpdateInstance

This API is used to modify the name and description of an instance.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --description
    optional    string    body    Description of an instance.
    
    0–1,024 characters [Do not use angle brackets (><) or start with the following characters in full-width or half-width forms: =+-@](tag:hcs)
    > The backslash (\\) and quotation mark (") are special characters for JSON messages. When using these characters in a parameter value, add the escape character (\\) before the characters, for example, **\\\\** and **\\\"**.
  --enable_acl
    optional    boolean    body    ACL[ (only for the AMQP version)](tag:hws,hws_hk,hws_eu,srg).
  --enable_publicip
    optional    boolean    body    Whether to enable public access for the RabbitMQ instance.
      - **true**: enable
      - **false**: disable
  --enterprise_project_id
    optional    string    body    Enterprise project.
  --maintain_begin
    optional    string    body    Time at which the maintenance window starts. The format is HH:mm:ss.
      - The start time and end time of the maintenance time window must indicate the time segment of a supported maintenance time window.
      - The start time must be set to 22:00:00, 02:00:00, 06:00:00, 10:00:00, 14:00:00, or 18:00:00.
      - The start time and end time must be set in pairs. If the start time is left blank, the end time must also be left blank. In this case, the system automatically sets the start time to 02:00:00.
  --maintain_end
    optional    string    body    Time at which the maintenance window ends. The format is HH:mm:ss.
      - The start time and end time of the maintenance time window must indicate the time segment of a supported maintenance time window.
      - The end time is four hours later than the start time. For example, if the start time is 22:00:00, the end time is 02:00:00.
      - The start time and end time must be set in pairs. If the end time is left blank, the start time is also left blank. In this case, the system automatically sets the end time to 06:00:00.
  --name
    optional    string    body    Instance name.
    
    An instance name consists of 4 to 64 characters including letters, digits, and hyphens (-) and must start with a letter.
  --publicip_id
    optional    string    body    ID of the EIP bound to a RabbitMQ instance.
    
    This parameter is mandatory if public access is enabled (that is, **enable_publicip** is set to **true**).
    
    To obtain the EIP ID, call the API for querying the EIP list by referring to [[Elastic IP API Reference](https://support.huaweicloud.com/api-eip/ListPublicipsV3.html)](tag:hws)[[Elastic IP API Reference](https://support.huaweicloud.com/intl/en-us/api-eip/ListPublicipsV3.html)](tag:hws_hk)[[Elastic IP API Reference](https://support.huaweicloud.com/eu/api-eip/ListPublicipsV3.html)](tag:hws_eu)[*Elastic IP API Reference*](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,srg,dt).
  --security_group_id
    optional    string    body    Security group ID.
    
    To obtain the security group ID, call the API for querying the security group list by referring to [[Virtual Private Cloud API Reference](https://support.huaweicloud.com/api-vpc/vpc_apiv3_0011.html)](tag:hws)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_apiv3_0011.html)](tag:hws_hk)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/eu/api-vpc/vpc_apiv3_0011.html)](tag:hws_eu)[*Virtual Private Cloud API Reference*](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,srg,dt).
```

## Examples

1. Run `hcloud RabbitMQ UpdateInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RabbitMQ UpdateInstance --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "enable_acl": true,
    "enable_publicip": true,
    "enterprise_project_id": "value",
    "maintain_begin": "value",
    "maintain_end": "value",
    "name": "value",
    "publicip_id": "value",
    "security_group_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RabbitMQ UpdateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
