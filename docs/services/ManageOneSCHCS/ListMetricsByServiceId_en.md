# ListMetricsByServiceId

Query metrics of a specified cloud service.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/metering/v3.0/service/{{service_id}}/metrics`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Language information.
  --service_id
    required    string    path    Cloud service ID.
  --region_id
    optional    string    query    Region ID.
```

## Examples

```bash
hcloud ManageOneSCHCS ListMetricsByServiceId --cli-profile=profileName --service_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metrics": [
    {
      "cdr_folder_name": null,
      "cdr_parse_rule": "{\"ruleType\":\"getFixMeterValueFromFixedValue\",\"fixValue\":1}",
      "cloud_service_type_code": "hws.service.type.ec2",
      "cloud_service_type_name": null,
      "create_at": 0,
      "display_name": "{\"zh_CN\":\"ECS\",\"en_US\":\"ECS\"}",
      "id": "9",
      "meter_calcu_type": null,
      "meter_key": "ECS",
      "meter_name": "{\"zh_CN\":\"ECS\",\"en_US\":\"ECS\"}",
      "meter_type": "flavor",
      "meter_unit": "{\"zh_CN\":\"Number-Hour\",\"en_US\":\"Number-Hour\"}",
      "protocol_type": "outer",
      "rate_parse_rule": "{\"ruleType\":\"GetFlavorValueFromResourceSpecCode\"}",
      "region_id": null,
      "request_template": null,
      "request_url": "https://${node.ip}:${node.port}/v1.0/resource-tags/flavor",
      "resource_type_code": "hws.resource.type.vm",
      "response_template": "{\u003c#if Header.HttpCode != 200\u003e\"retCode\" : \"${Header.HttpCode}\",\"errorMsg\": \"HttpCode is not 200!\"\u003c#elseif Body?? \u0026\u0026 Body.resources?? \u0026\u0026 (Body.resources?size\u003e0)\u003e\"retCode\" : \"00000000\",\"flavors\":[\u003c#list Body.resources as flavor\u003e\u003c#if flavor.resource_id?? \u0026\u0026 flavor.tags?? \u0026\u0026 flavor.tags.name?? \u0026\u0026 flavor.tags.display_name??\u003e\u003c#if flavor.resource_id?starts_with(\"physical.\")\u003e\u003c#else\u003e{\"resourceType\":\"${resourceType}\",\"regionId\":\"${regionId}\",\"specType\":\"flavor\",\"meterId\":\"${flavorMeterId}\",\"specId\":\"${flavor.resource_id}\",\"specName\":\"${flavor.tags.name[0]?lower_case?trim}\",\"specDetail\":\"{\\\"zh_CN\\\":\\\"${flavor.tags.display_name[0]?trim}\\\",\\\"en_US\\\":\\\"${flavor.tags.display_name[0]?trim}\\\"}\"}\u003c/#if\u003e\u003c/#if\u003e\u003c#if flavor_has_next\u003e,\u003c/#if\u003e\u003c/#list\u003e]\u003c#else\u003e\"retCode\" : \"00000000\",\"flavors\":[]\u003c/#if\u003e}",
      "service_id": "ecs",
      "spec_defines": [
        {
          "az_id": null,
          "cloud_infra_id": null,
          "id": "2f511dd8-f5cc-4c47-8dcf-81a2b952882c",
          "is_active": true,
          "is_delete": false,
          "meter_id": "9",
          "region_id": "cn-global-192167230",
          "resource_type": "hws.resource.type.vm",
          "spec_detail": "{\"zh_CN\":\"FCD_2U2G20G\",\"en_US\":\"FCD_2U2G20G\"}",
          "spec_id": "6379bc19-b7c5-44f7-9b40-7455cb4a09fc",
          "spec_name": "fcd_2u2g20g",
          "time_stamp": 1631929967000
        }
      ],
      "spec_type": "flavor",
      "state": "active"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
