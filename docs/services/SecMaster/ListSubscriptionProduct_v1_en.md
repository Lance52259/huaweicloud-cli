# ListSubscriptionProduct

This API is used to query the SecMaster offerings available at the current site.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/subscriptions/products`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    Current environment language. **zh-cn**: simplified Chinese; **en-us**: English.
```

## Examples

```bash
hcloud SecMaster ListSubscriptionProduct/v1 --cli-profile=profileName --project_id=value --X-Language=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  basic.cloud_service_type
    string    Main service type of the cloud service product. The default value is **xxx.service.type.sa** for SecMaster.
  basic.resource_type
    string    Resource type code.
  basic.resource_spec_code
    string    Resource specification code.
  basic.resource_size_measure_id
    integer    Resource capacity measurement ID.
  basic.usage_factor
    string    Usage factor. This parameter is mandatory for pay-per-use billing. The value is the same as the usage factor in SDRs. The mappings between cloud services and usage factors are as follows:
    Currently, SecMaster supports the following options:
    **duration**: time. This is mainly used for the basic, standard, and professional editions.
    **count**: times. This is mainly used for security orchestration.
    **flow**: traffic. This is mainly used for log analysis and collection.
    **retention**: retention. This is mainly used for log retention.
  basic.usage_measure_id
    integer    Usage measurement unit. This parameter is mandatory for a pay-per-use inquiry. For example, the resources are billed by the hour, the usage value is 1, and the usage measurement unit is hour. The options are:
    **4**: hour
    **10**: GB. Bandwidth usage is measured in GB based on traffic.
    **11**: MB. Bandwidth usage is measured in MB based on traffic.
    **13**: Byte. The bandwidth usage is measured by byte based on traffic.
  basic.region_id
    string    Code of the current region. The default value is null, indicating the current region.
  standard.cloud_service_type
    string    Main service type of the cloud service product. The default value is **xxx.service.type.sa** for SecMaster.
  standard.resource_type
    string    Resource type code.
  standard.resource_spec_code
    string    Resource specification code.
  standard.resource_size_measure_id
    integer    Resource capacity measurement ID.
  standard.usage_factor
    string    Usage factor. This parameter is mandatory for pay-per-use billing. The value is the same as the usage factor in SDRs. The mappings between cloud services and usage factors are as follows:
    Currently, SecMaster supports the following options:
    **duration**: time. This is mainly for the basic, standard, and professional editions.
    **count**: times. This is mainly used for security orchestration.
    **flow**: traffic. This is mainly used for log analysis and collection.
    **retention**: retention. This is mainly used for log retention.
  standard.usage_measure_id
    integer    Usage measurement unit. This parameter is mandatory for a pay-per-use inquiry. For example, the resources are billed by the hour, the usage value is 1, and the usage measurement unit is hour. The options are:
    **4**: hour
    **10**: GB. Bandwidth usage is measured in GB based on traffic.
    **11**: MB. Bandwidth usage is measured in MB based on traffic.
    **13**: Byte. The bandwidth usage is measured by byte based on traffic.
  standard.region_id
    string    Code of the current region. The default value is null, indicating the current region.
  professional.cloud_service_type
    string    Main service type of the cloud service product. The default value is **xxx.service.type.sa** for SecMaster.
  professional.resource_type
    string    Resource type code.
  professional.resource_spec_code
    string    Resource specification code.
  professional.resource_size_measure_id
    integer    Resource capacity measurement ID.
  professional.usage_factor
    string    Usage factor. This parameter is mandatory for pay-per-use billing. The value is the same as the usage factor in SDRs. The mappings between cloud services and usage factors are as follows.
    Currently, SecMaster supports the following options:
    **duration**: time. This is mainly used for the basic, standard, and professional editions.
    **count**: times. This is mainly used for security orchestration.
    **flow**: traffic. This is mainly used for log analysis and collection.
    **retention**: retention. This is mainly used for log retention.
  professional.usage_measure_id
    integer    Usage measurement unit. This parameter is mandatory for a pay-per-use inquiry. For example, the resources are billed by the hour, the usage value is 1, and the usage measurement unit is hour. The options are:
    **4**: hour
    **10**: GB. Bandwidth usage is measured in GB based on traffic.
    **11**: MB. Bandwidth usage is measured in MB based on traffic.
    **13**: Byte. The bandwidth usage is measured by byte based on traffic.
  professional.region_id
    string    Code of the current region. The default value is null, indicating the current region.
  large_screen.cloud_service_type
    string    Main service type of the cloud service product. The default value is **xxx.service.type.sa** for SecMaster.
  large_screen.resource_type
    string    Resource type code.
  large_screen.resource_spec_code
    string    Resource specification code.
  large_screen.resource_size_measure_id
    integer    Resource capacity measurement ID.
  large_screen.usage_factor
    string    Usage factor. This parameter is mandatory for pay-per-use billing. The value is the same as the usage factor in SDRs. The mappings between cloud services and usage factors are as follows.
    Currently, SecMaster supports the following options:
    **duration**: time. This is mainly used for the basic, standard, and professional editions.
    **count**: times. This is mainly used for security orchestration.
    **flow**: traffic. This is mainly used for log analysis and collection.
    **retention**: retention. This is mainly used for log retention.
  large_screen.usage_measure_id
    integer    Usage measurement unit. This parameter is mandatory for a pay-per-use inquiry. For example, the resources are billed by the hour, the usage value is 1, and the usage measurement unit is hour. The options are:
    **4**: hour
    **10**: GB. Bandwidth usage is measured in GB based on traffic.
    **11**: MB. Bandwidth usage is measured in MB based on traffic.
    **13**: Byte. The bandwidth usage is measured by byte based on traffic.
  large_screen.region_id
    string    Code of the current region. The default value is null, indicating the current region.
  log_collection.cloud_service_type
    string    Main service type of the cloud service product. The default value is **xxx.service.type.sa** for SecMaster.
  log_collection.resource_type
    string    Resource type code.
  log_collection.resource_spec_code
    string    Resource specification code.
  log_collection.resource_size_measure_id
    integer    Resource capacity measurement ID.
  log_collection.usage_factor
    string    Usage factor. This parameter is mandatory for pay-per-use billing. The value is the same as the usage factor in SDRs. The mappings between cloud services and usage factors are as follows.
    Currently, SecMaster supports the following options:
    **duration**: time. This is mainly used for the basic, standard, and professional editions.
    **count**: times. This is mainly used for security orchestration.
    **flow**: traffic. This is mainly used for log analysis and collection.
    **retention**: retention. This is mainly used for log retention.
  log_collection.usage_measure_id
    integer    Usage measurement unit. This parameter is mandatory for a pay-per-use inquiry. For example, the resources are billed by the hour, the usage value is 1, and the usage measurement unit is hour. The options are:
    **4**: hour
    **10**: GB. Bandwidth usage is measured in GB based on traffic.
    **11**: MB. Bandwidth usage is measured in MB based on traffic.
    **13**: Byte. The bandwidth usage is measured by byte based on traffic.
  log_collection.region_id
    string    Code of the current region. The default value is null, indicating the current region.
  log_retention.cloud_service_type
    string    Main service type of the cloud service product. The default value is **xxx.service.type.sa** for SecMaster.
  log_retention.resource_type
    string    Resource type code.
  log_retention.resource_spec_code
    string    Resource specification code.
  log_retention.resource_size_measure_id
    integer    Resource capacity measurement ID.
  log_retention.usage_factor
    string    Usage factor. This parameter is mandatory for pay-per-use billing. The value is the same as the usage factor in SDRs. The mappings between cloud services and usage factors are as follows.
    Currently, SecMaster supports the following options:
    **duration**: time. This is mainly used for the basic, standard, and professional editions.
    **count**: times. This is mainly used for security orchestration.
    **flow**: traffic. This is mainly used for log analysis and collection.
    **retention**: retention. This is mainly used for log retention.
  log_retention.usage_measure_id
    integer    Usage measurement unit. This parameter is mandatory for a pay-per-use inquiry. For example, the resources are billed by the hour, the usage value is 1, and the usage measurement unit is hour. The options are:
    **4**: hour
    **10**: GB. Bandwidth usage is measured in GB based on traffic.
    **11**: MB. Bandwidth usage is measured in MB based on traffic.
    **13**: Byte. The bandwidth usage is measured by byte based on traffic.
  log_retention.region_id
    string    Code of the current region. The default value is null, indicating the current region.
  log_analysis.cloud_service_type
    string    Main service type of the cloud service product. The default value is **xxx.service.type.sa** for SecMaster.
  log_analysis.resource_type
    string    Resource type code.
  log_analysis.resource_spec_code
    string    Resource specification code.
  log_analysis.resource_size_measure_id
    integer    Resource capacity measurement ID.
  log_analysis.usage_factor
    string    Usage factor. This parameter is mandatory for pay-per-use billing. The value is the same as the usage factor in SDRs. The mappings between cloud services and usage factors are as follows.
    Currently, SecMaster supports the following options:
    **duration**: time. This is mainly used for the basic, standard, and professional editions.
    **count**: times. This is mainly used for security orchestration.
    **flow**: traffic. This is mainly used for log analysis and collection.
    **retention**: retention. This is mainly used for log retention.
  log_analysis.usage_measure_id
    integer    Usage measurement unit. This parameter is mandatory for a pay-per-use inquiry. For example, the resources are billed by the hour, the usage value is 1, and the usage measurement unit is hour. The options are:
    **4**: hour
    **10**: GB. Bandwidth usage is measured in GB based on traffic.
    **11**: MB. Bandwidth usage is measured in MB based on traffic.
    **13**: Byte. The bandwidth usage is measured by byte based on traffic.
  log_analysis.region_id
    string    Code of the current region. The default value is null, indicating the current region.
  soar.cloud_service_type
    string    Main service type of the cloud service product. The default value is **xxx.service.type.sa** for SecMaster.
  soar.resource_type
    string    Resource type code.
  soar.resource_spec_code
    string    Resource specification code.
  soar.resource_size_measure_id
    integer    Resource capacity measurement ID.
  soar.usage_factor
    string    Usage factor. This parameter is mandatory for pay-per-use billing. The value is the same as the usage factor in SDRs. The mappings between cloud services and usage factors are as follows.
    Currently, SecMaster supports the following options:
    **duration**: time. This is mainly used for the basic, standard, and professional editions.
    **count**: times. This is mainly used for security orchestration.
    **flow**: traffic. This is mainly used for log analysis and collection.
    **retention**: retention. This is mainly used for log retention.
  soar.usage_measure_id
    integer    Usage measurement unit. This parameter is mandatory for a pay-per-use inquiry. For example, the resources are billed by the hour, the usage value is 1, and the usage measurement unit is hour. The options are:
    **4**: hour
    **10**: GB. Bandwidth usage is measured in GB based on traffic.
    **11**: MB. Bandwidth usage is measured in MB based on traffic.
    **13**: Byte. The bandwidth usage is measured by byte based on traffic.
  soar.region_id
    string    Code of the current region. The default value is null, indicating the current region.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "basic": {
    "cloud_service_type": "xxx.service.type.sa",
    "region_id": "demo-region",
    "resource_size_measure_id": 14,
    "resource_spec_code": "secmaster.basic",
    "resource_type": "xxx.resource.type.secmaster.typical",
    "usage_factor": "duration",
    "usage_measure_id": 4
  },
  "large_screen": {
    "cloud_service_type": "xxx.service.type.sa",
    "region_id": "demo-region",
    "resource_size_measure_id": 14,
    "resource_spec_code": "cspm.largescreen",
    "resource_type": "xxx.resource.type.secmaster.cspm",
    "usage_factor": "duration",
    "usage_measure_id": 4
  },
  "log_analysis": {
    "cloud_service_type": "xxx.service.type.sa",
    "region_id": "demo-region",
    "resource_size_measure_id": 10,
    "resource_spec_code": "secmaster.basic",
    "resource_type": "xxx.resource.type.secmaster.siem",
    "usage_factor": "flow",
    "usage_measure_id": 10
  },
  "log_collection": {
    "cloud_service_type": "xxx.service.type.sa",
    "region_id": "demo-region",
    "resource_size_measure_id": 10,
    "resource_spec_code": "secmaster.basic",
    "resource_type": "xxx.resource.type.secmaster.siem",
    "usage_factor": "flow",
    "usage_measure_id": 10
  },
  "log_retention": {
    "cloud_service_type": "xxx.service.type.sa",
    "region_id": "demo-region",
    "resource_size_measure_id": 17,
    "resource_spec_code": "secmaster.basic",
    "resource_type": "xxx.resource.type.secmaster.siem",
    "usage_factor": "retention",
    "usage_measure_id": 17
  },
  "professional": {
    "cloud_service_type": "xxx.service.type.sa",
    "region_id": "demo-region",
    "resource_size_measure_id": 14,
    "resource_spec_code": "secmaster.professional",
    "resource_type": "xxx.resource.type.secmaster.typical",
    "usage_factor": "duration",
    "usage_measure_id": 4
  },
  "soar": {
    "cloud_service_type": "xxx.service.type.sa",
    "region_id": "demo-region",
    "resource_size_measure_id": 14,
    "resource_spec_code": "soar.action",
    "resource_type": "xxx.resource.type.secmaster.soar",
    "usage_factor": "count",
    "usage_measure_id": 14
  },
  "standard": {
    "cloud_service_type": "xxx.service.type.sa",
    "region_id": "demo-region",
    "resource_size_measure_id": 14,
    "resource_spec_code": "secmaster.standard",
    "resource_type": "xxx.resource.type.secmaster.typical",
    "usage_factor": "duration",
    "usage_measure_id": 4
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
