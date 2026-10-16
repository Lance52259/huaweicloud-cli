# ShowDirectConnectLocation

This API is used to query details about a Direct Connect location.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/direct-connect-locations/{{direct_connect_location_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --direct_connect_location_id
    required    string    path    Specifies the Direct Connect location ID.
```

## Examples

```bash
hcloud DC ShowDirectConnectLocation --cli-profile=profileName --project_id=value --direct_connect_location_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  direct_connect_location
    string    -
  direct_connect_location.address
    string    -
  direct_connect_location.address.en_us
    string    English name.
  direct_connect_location.address.zh_cn
    string    Chinese Name
  direct_connect_location.available_port_speeds
    array    Specifies available port types at the Direct Connect location.
  direct_connect_location.created_time
    string    Specifies the time when the Direct Connect location was created.
  direct_connect_location.description
    string    Provides supplementary information about the Direct Connect location.
  direct_connect_location.id
    string    Specifies the ID of the Direct Connect location.
  direct_connect_location.latitude
    string    Specifies the latitude of the Direct Connect location.
  direct_connect_location.locales
    string    -
  direct_connect_location.locales.en_us
    string    Specifies the region name in English.
  direct_connect_location.locales.zh_cn
    string    Specifies the region name in Chinese.
  direct_connect_location.longitude
    string    Specifies the longitude of the Direct Connect location.
  direct_connect_location.name
    string    Specifies the name of the Direct Connect location.
  direct_connect_location.provider_list
    string    -
  direct_connect_location.provider_list.description
    string    Provides supplementary information about the carrier.
  direct_connect_location.provider_list.id
    string    Specifies the carrier ID.
  direct_connect_location.provider_list.provider_value
    string    -
  direct_connect_location.provider_list.provider_value.en_us
    string    Specifies the carrier name in English.
  direct_connect_location.provider_list.provider_value.zh_cn
    string    Chinese name
  direct_connect_location.provider_list.short_name
    string    Specifies the carrier name abbreviation.
  direct_connect_location.provider_list.type
    string    Specifies the carrier type.
  direct_connect_location.public_border_group
    string    Specifies the public border group that the Direct Connect location belongs to.
  direct_connect_location.region_id
    string    Specifies the region that the Direct Connect location belongs to.
  direct_connect_location.site_code
    string    Specifies the site code of the Direct Connect location.
  direct_connect_location.updated_time
    string    Specifies the time when the Direct Connect location was updated.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "direct_connect_location": {
    "address": {
      "en_us": "china-jiangsu-suzhou-A21",
      "zh_cn": "China Jiangsu Suzhou AZ1"
    },
    "available_port_speeds": [
      "40GE",
      "10GE"
    ],
    "created_time": "string",
    "description": "direct-connect-location-description",
    "id": "deddb081-a65b-4d3f-881a-c6a60114e9ad",
    "latitude": "170.1",
    "locales": {
      "en_us": "hangzhou-Odin",
      "zh_cn": "Hangzhou Odin"
    },
    "longitude": "100.2",
    "name": "cn-north-beijing-langfang",
    "provider_list": [
      {
        "description": "China Mobile",
        "id": "cef6293371db41929ffd7459d5fd6e01",
        "provider_value": {
          "en_us": "hangzhou-Odin",
          "zh_cn": "hangzhou-Odin"
        },
        "short_name": "cmcc",
        "type": "LEVEL_ONE"
      }
    ],
    "public_border_group": "center",
    "region_id": "d8215fcf-becf-edf7-8649-260ed504b226",
    "site_code": "area-subArea-city",
    "updated_time": "string"
  },
  "request_id": "e09daf2d-7689-4815-812e-bd9e12a53906"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
