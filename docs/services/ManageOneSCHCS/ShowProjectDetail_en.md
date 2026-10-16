# ShowProjectDetail

Query project details.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.1/projects/b0d6548437db4bc58eebbf83d812fed1"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|1200 times/minute|
|Throughput|200 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.1/projects/{{project_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --service_id
    optional    string    query    Service ID that contains 1 to 255 characters.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowProjectDetail --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "project": {
    "attachment_id": null,
    "attachment_name": null,
    "attachment_size": 0,
    "contract_number": null,
    "create_user_id": "3f148cde03b04789a51a4ae5c914a414",
    "create_user_name": "bss_admin",
    "description": "",
    "display_name": "a",
    "domain_id": "cbebd8695e07400d97afedf2a1e96fd9",
    "enabled": true,
    "iam_project_name": "a",
    "id": "324a386213b341d28c1860c3a62e718b",
    "is_shared": false,
    "is_support_hws_service": false,
    "name": "a",
    "owner_id": null,
    "owner_name": null,
    "quota_unit_id": "xxx",
    "region_name": null,
    "regions": [],
    "tenant_id": "2eee1435-7074-4a55-83e6-3e14b62f5c20",
    "tenant_name": "CodeCheck_zts",
    "tenant_type": "vdc"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
