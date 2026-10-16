# GetAssignRoles

Query permissions of an agency.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/vdc-agencies/06b38f8a54f7454d92c7768c627019ab/roles"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|210 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/vdc-agencies/{{agency_id}}/roles`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --agency_id
    required    string    path    Indicates the agency ID.
```

## Examples

```bash
hcloud ManageOneSCHCS GetAssignRoles --cli-profile=profileName --agency_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "roles": [
    {
      "app_name": null,
      "catalog": "VDC",
      "cloud_platform": null,
      "description": "Permission to manage services in the VDC that the user group belongs to and its lower-level VDCs",
      "description_cn": "Permission to manage services in the VDC that the user group belongs to and its lower-level VDCs",
      "display_name": "VDC Admin",
      "domain_id": null,
      "domain_name": null,
      "flag": "",
      "id": "52c77e00ef5e430fbabb6a1b18b20ca3",
      "inherit": false,
      "name": "vdc_adm",
      "policy": null,
      "projects": [
        {
          "display_name": "xxx",
          "id": "ffc8ff410bed405db4574a237213247e",
          "name": "xxx"
        }
      ],
      "tag": null,
      "type": "XA",
      "vdcs": []
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
