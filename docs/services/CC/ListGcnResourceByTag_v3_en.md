# ListGcnResourceByTag

This API is used to query central networks by tag.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/gcn/resource-instances/filter`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    string    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --offset
    optional    string    query    Offset. The query starts from the next piece of data indexed by this parameter. This parameter is not required when you query the resources on the first page. The value in the response returned for querying the resources on the previous page will be included in this parameter for querying the resources on subsequent pages. This parameter is not available when **action** is set to **count**. If **action** is set to **filter**, the value must be a positive integer, and the default value is **0**.
  --matches.[N].key
    optional    string    body    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --matches.[N].value
    optional    string    body    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
  --sys_tags.[N].key
    optional    string    body    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --sys_tags.[N].values.[N]
    optional    array<string>    body    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
  --tags.[N].key
    optional    string    body    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --tags.[N].values.[N]
    optional    array<string>    body    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
  --without_any_tag
    optional    boolean    body    Excluded tag. If this parameter is set to **true**, all resources without tags are queried. In this case, the **tags** parameter is ignored.
```

## Examples

1. Run `hcloud CC ListGcnResourceByTag/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListGcnResourceByTag/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "sys_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud CC ListGcnResourceByTag/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
      "resource_detail": {
        "central_network": {
          "created_at": "2023-10-09T06:22:40.856Z",
          "domain_id": "XXX",
          "enterprise_project_id": "0",
          "id": "e096c86f-817c-418c-945c-6b1d8860a15d",
          "name": "name",
          "state": "CREATING",
          "updated_at": "2023-10-09T06:22:40.856Z"
        }
      },
      "resource_id": "e096c86f-817c-418c-945c-6b1d8860a15d",
      "resource_name": "name",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
