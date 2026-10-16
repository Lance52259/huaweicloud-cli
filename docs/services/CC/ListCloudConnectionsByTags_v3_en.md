# ListCloudConnectionsByTags

This API is used to query cloud connections by tag.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/cloud-connections/filter`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --tags.[N].key
    required    string    body    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --tags.[N].values.[N]
    required    array<string>    body    List of values with the same key.
```

## Examples

1. Run `hcloud CC ListCloudConnectionsByTags/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListCloudConnectionsByTags/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CC ListCloudConnectionsByTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cloud_connections": [
    {
      "admin_state_up": true,
      "bandwidth_package_number": 0,
      "created_at": "2023-09-20T08:28:28Z",
      "description": "cloud-connection description",
      "domain_id": "XXX",
      "enterprise_project_id": "0",
      "id": "XXX",
      "inter_region_bandwidth_number": 0,
      "name": "cloud-connection name",
      "network_instance_number": 0,
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value2"
        }
      ],
      "updated_at": "2023-09-20T08:28:28Z",
      "used_scene": "vpc"
    }
  ],
  "page_info": {
    "current_count": 30,
    "previous_marker": "XXX"
  },
  "request_id": "ab44eb7776995d84a7580fe6a7bd7629"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
