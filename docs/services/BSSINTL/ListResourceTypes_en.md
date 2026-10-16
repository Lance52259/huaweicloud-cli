# ListResourceTypes

This API is used to query the resource types on the partner sales platform.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/products/resource-types`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Language.zh_CN: Chinese.en_US: English.Default value: zh_CN
  --limit
    optional    integer    query    Number of records queried each time. The default value is 10.
  --offset
    optional    integer    query    Offset, which starts from 0. The default value is 0. NOTE: This parameter is used for pagination. Retain its default value 0 if pagination is not required. offset indicates the offset relative to the first data record among all that meets the conditions configured. If you set offset to 1, the second and subsequent data records are returned.For example, there are 10 data records, and if you set limit to 10 and offset to 1, the second to the tenth data records are returned.
```

## Examples

```bash
hcloud BSSINTL ListResourceTypes --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number.
  resource_types.[N].resource_type_code
    string    Resource type code. For example, the resource type code of ECS is hws.resource.type.vm.
  resource_types.[N].resource_type_name
    string    Resource type name.
  resource_types.[N].resource_type_desc
    string    Resource type description.
  resource_types.[N].service_type_code
    string    Code of the service type which a resource belongs to. Example: hws.service.type.offline.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resource_types": [
    {
      "resource_type_code": "hws.resource.type.workspacehost.desktop",
      "resource_type_desc": "Cloud Desktop",
      "resource_type_name": "Cloud Desktop",
      "service_type_code": "hws.service.type.workspacehost"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
