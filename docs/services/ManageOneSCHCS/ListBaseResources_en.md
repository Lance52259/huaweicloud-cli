# ListBaseResources

Check whether resource operations (including change and deletion) are allowed by the policy.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/resource/v3.0/resources`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    required    integer    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 1000. The default value is 10.
  --start
    required    integer    query    Indicates the start position for pagination query. The default value is 0.
  --extendParam
    optional    string    query    Indicates query condition.
```

## Examples

```bash
hcloud ManageOneSCHCS ListBaseResources --cli-profile=profileName --limit=1 --start=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "az_id": null,
      "cloud_infra_id": null,
      "cloud_resource_type": "sg",
      "create_order_no": null,
      "create_time": null,
      "create_user_display_name": null,
      "create_user_id": null,
      "create_user_name": null,
      "delete_order_no": null,
      "domain_id": "a422b50f743a4f92ae8e747a497c2f31",
      "domain_name": "xxx",
      "enterprise_project_id": "0",
      "enterprise_project_name": "default",
      "expire_date": null,
      "expired_days": null,
      "ext_primary_key": "FF89B881-C70E-45F2-BE4A-583D4967105B_MO-XXX_",
      "federation_domain_id": null,
      "federation_idp_id": null,
      "federation_region_id": null,
      "federation_user_name": null,
      "id": "ff89b881-c70e-45f2-be4a-583d4967105b",
      "inferface": false,
      "isDelEpsProResourceRel": false,
      "is_in_recyclebin": false,
      "product_id": null,
      "project_display_name": "mo-xxx_rp_xxx(mo-xxx_rp_xxx)",
      "project_id": "0d9f98a41439408e8a420a6d94359e55",
      "project_name": "mo-xxx_rp_xxx",
      "qFlag": null,
      "region_id": "mo-xx",
      "region_name": "Great Beta",
      "resource_name": "default",
      "resource_owner": null,
      "resource_status": "normal",
      "resource_type_display_name": "Security Group",
      "resource_type_name": "CLOUD_SG_INSTANCE",
      "running_status": null,
      "service_id": "sg",
      "service_name": "Security Group",
      "service_type": "Security Group",
      "support_tms": "",
      "tag_info": "",
      "tag_list": [],
      "tenancy": "0",
      "updated_at": null,
      "vdc_id": "e32eba1-c9ca-451a-b660-0813e61d334c",
      "vdc_name": "xxx"
    }
  ],
  "total": 10
}
```

## Common Error Codes

No built-in error code data for this service.
