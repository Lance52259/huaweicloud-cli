# ShowMetering

This API is used to query the task pricing details.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/metering`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud DRS ShowMetering/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  product_info_list.[N].id
    string    ID, which is used to identify the mapping between the inquiry result and the request and must be unique in an inquiry.
  product_info_list.[N].cloud_service_type
    string    Service type code of the purchased product. For example, the service type code for EC2 is **hws.service.type.ec2**.
    Value: **hws.service.type.drs**
  product_info_list.[N].resource_type
    string    Resource type code of the purchased product. For example, the resource type code for VMs in EC2 is **hws.resource.type.vm**.
    **hws.resource.type.drs.instance**: instance
    **hws.resource.type.drs.vm**: VM
    **hws.resource.type.drs.volume**: volume (disk)
    **dbs.instanceName**: instance name (adapted to DT)
    **hws.resource.type.drs.flow**: flow (DRS traffic fee)
    **dbs.tag**: tag (user tag)
    **dbs.enterpriseProjectId**: enterprise project ID
  product_info_list.[N].resource_spec_code
    string    Specifies the resource specifications code of the purchased product. For example, the value for VMs of the small specifications is **m1.tiny**.
  product_info_list.[N].resource_size
    integer    Resource capacity measurement ID.
  product_info_list.[N].usage_factor
    string    Specifies the usage factor. This parameter is mandatory for a pay-per-use task. The value is the same as the usage factor of SDRs. The mappings between cloud services and usage factors are as follows:
    - Duration: Cloud server.
    - flow: traffic.
  product_info_list.[N].usage_value
    number    Specifies the usage value. This parameter is mandatory for a pay-per-use task. For example, the resources are billed by hour, the usage value is 1, and the usage measurement unit is hour.
  product_info_list.[N].usage_measure_id
    integer    Specifies the usage measurement unit. This parameter is mandatory for a pay-per-use task. For example, the resources are billed by hour, the usage value is 1, and the usage measurement unit is hour.
    - **4**: hour
    - **10**: GB
    - **11**: MB
    - **13**: Byte
    - **17**: FLOW_GB
  product_info_list.[N].resource_size_measure_id
    integer    Specifies the resource capacity. It can be the subscribed volume size or bandwidth size.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "product_info_list": [
    {
      "cloud_service_type": "hws.service.type.drs",
      "id": "78f3a9f1-3d8d-43f0-acc4-ee93f8a9d934",
      "resource_size": 1,
      "resource_spec_code": "drs.lg.dr",
      "resource_type": "hws.resource.type.drs.vm",
      "usage_factor": "Duration",
      "usage_measure_id": 4,
      "usage_value": 1
    },
    {
      "cloud_service_type": "hws.service.type.drs",
      "id": "f52a74ce-5b11-4c5b-b365-488d9fc38882",
      "resource_size": 1,
      "resource_spec_code": "drs.flow.free",
      "resource_type": "hws.resource.type.drs.flow",
      "usage_factor": "flow",
      "usage_measure_id": 17,
      "usage_value": 1
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
