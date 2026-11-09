# UpdateInstance

This API is used to modify the name and description of an instance.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RabbitMQ UpdateInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RabbitMQ UpdateInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "enable_acl": true,
    "enable_publicip": true,
    "enterprise_project_id": "string",
    "maintain_begin": "string",
    "maintain_end": "string",
    "name": "string",
    "publicip_id": "string",
    "security_group_id": "string"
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
hcloud RabbitMQ UpdateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
