# ListEndPoints

Query the endpoint list.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/serviceaccess/v3.0/endpoints`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID. The value can contain 0 to 64 characters.
  --service_name
    optional    string    query    Indicates the service name, which can be nova, cinder, or neutron. The value can contain 0 to 64 characters.
  --service_type
    optional    string    query    Indicates the service type. The value can contain 0 to 32 characters.
```

## Examples

```bash
hcloud ManageOneOCHCS ListEndPoints --cli-profile=profileName --cloud_infra_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "endpoints": [
    {
      "cloud_infra_id": "NFVI_xian-alpha-2",
      "deploy_region": "1",
      "domainname": "*.*.*.*",
      "enabled": true,
      "id": "17a8e5d9f3f343e4ab633b0f74b3485a",
      "ip": "x.x.x.x",
      "name": null,
      "port": "443",
      "region_id": "xian-alpha-2",
      "service_id": "380b128f973f4db9a728cad12a983683",
      "service_name": "ironic",
      "service_type": "baremetal",
      "type": "NFVI",
      "url": "https",
      "version": "V100R006C10SPC300"
    },
    {
      "cloud_infra_id": "NFVI_xian-alpha-2",
      "deploy_region": "1",
      "domainname": "*.*.*.*",
      "enabled": true,
      "id": "28a873c97445495fb5229f46adae2c2b",
      "ip": "x.x.x.x",
      "name": null,
      "port": "443",
      "region_id": "xian-alpha-2",
      "service_id": "0ee885ef239e4bf7b7764468fd3eeb96",
      "service_name": "nova-ext",
      "service_type": "compute-ext",
      "type": "NFVI",
      "url": "https",
      "version": "V100R006C10SPC300"
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.
