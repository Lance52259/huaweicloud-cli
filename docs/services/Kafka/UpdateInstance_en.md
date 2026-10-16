# UpdateInstance

This API is used to modify the instance information.

- Service: Kafka (Kafka)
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
    
    The description supports up to 1024 characters. [Do not use angle brackets (><) or start with the following characters in full-width or half-width forms: =+-@](tag:hcs,fcs)
    
    > The backslash (\\\) and quotation mark (") are special characters for JSON messages. When using these characters in a parameter value, add the escape character (\\\) before the characters, for example, **\\** and **\"**.
  --enterprise_project_id
    optional    string    body    Enterprise project.
  --maintain_begin
    optional    string    body    Time at which the maintenance window starts. The format is HH:mm:ss.
  --maintain_end
    optional    string    body    Time at which the maintenance window ends. The format is HH:mm:ss.
  --name
    optional    string    body    Instance name.
    
    An instance name starts with a letter, consists of 4 to 64 characters, and can contain only letters, digits, underscores (_), and hyphens (-).
  --retention_policy
    optional    string    body    Capacity threshold policy.
    
    Options:
    - **produce_reject**: New messages cannot be created.
    - **time_base**: The earliest messages are deleted.
  --security_group_id
    optional    string    body    Security group ID.
    
    To obtain the security group ID, call the API for querying the security group list by referring to [[Virtual Private Cloud API Reference](https://support.huaweicloud.com/api-vpc/vpc_apiv3_0011.html)](tag:hws)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_apiv3_0011.html)](tag:hws_hk)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/eu/api-vpc/vpc_apiv3_0011.html)](tag:hws_eu)[*Virtual Private Cloud API Reference*](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,srg,dt,ocb,hws_ocb,hcs,fcs).
```

## Examples

1. Run `hcloud Kafka UpdateInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka UpdateInstance --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "enterprise_project_id": "value",
    "maintain_begin": "value",
    "maintain_end": "value",
    "name": "value",
    "retention_policy": "value",
    "security_group_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka UpdateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
