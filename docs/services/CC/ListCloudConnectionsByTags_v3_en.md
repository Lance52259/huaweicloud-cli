# ListCloudConnectionsByTags

This API is used to query cloud connections by tag.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/cloud-connections/filter`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --tags.[N].key
    required    string    body    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --tags.[N].values.[N]
    required    array<string>    body    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListCloudConnectionsByTags/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListCloudConnectionsByTags/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "tags": [
      {
        "key": "key",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListCloudConnectionsByTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  page_info.next_marker
    string    Backward pagination identifier.
  page_info.previous_marker
    string    Forward pagination identifier.
  page_info.current_count
    integer    Number of the resources in the current list.
  cloud_connections.[N]
    array<string>    Cloud connection.
```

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
