# ListRegions

This API is used to view the region list.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/regions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    **Definition**:
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**:
    N/A
    **Range**:
    32-bit UUID
    **Default Value**:
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**:
    Enterprise project ID. If you plan enterprise projects based on your organization's plan, each enterprise project will have such an ID. After this parameter is configured, you can filter assets by enterprise project. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    0
```

## Examples

```bash
hcloud CFW ListRegions --cli-profile=profileName --project_id=value --fw_instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    object    **Definition**:
    Region list.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "description_cn": "Rwanda",
      "description_en": "Rwanda",
      "region_id": "RW",
      "region_type": 0,
      "superior_region_id": "AF"
    },
    {
      "description_cn": "Somalia",
      "description_en": "Somalia",
      "region_id": "SO",
      "region_type": 0,
      "superior_region_id": "AF"
    },
    {
      "description_cn": "Yemen",
      "description_en": "Yemen",
      "region_id": "YE",
      "region_type": 0,
      "superior_region_id": "AS"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
