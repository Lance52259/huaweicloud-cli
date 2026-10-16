# UpdateAccelerator

This API is used to update a global accelerator.

- Service: GA (GA)
- API Version: v1
- Request: `PUT /v1/accelerators/{{accelerator_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --accelerator_id
    required    string    path    Specifies the global accelerator ID.
  --accelerator.description
    optional    string    body    Specifies the description about the global accelerator. The value can contain 0 to 255 characters. The following characters are not allowed: <>
  --accelerator.name
    optional    string    body    Specifies the global accelerator name. The name can contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
```

## Examples

```bash
hcloud GA UpdateAccelerator --cli-profile=profileName --accelerator_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "accelerator": {
    "created_at": "2019-01-08T01:21:37.151Z",
    "description": "accelerator description new",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "enterprise_project_id": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
    "flavor_id": "00000000-0000-0000-0000-000000000000",
    "frozen_info": {
      "effect": 1,
      "scene": [
        "ARREAR",
        "POLICE"
      ],
      "status": 2
    },
    "id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
    "ip_sets": [
      {
        "area": "OUTOFCM",
        "ip_address": "208.188.100.1",
        "ip_type": "IPV4"
      }
    ],
    "name": "acceleratorNameNew",
    "status": "ACTIVE",
    "tags": [
      {
        "key": "tagKey",
        "value": "tagValue"
      }
    ],
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
