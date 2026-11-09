# ListGcnResourceByTag

This API is used to query central networks by tag.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/gcn/resource-instances/filter`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListGcnResourceByTag/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListGcnResourceByTag/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "matches": [
      {
        "key": "key",
        "value": "value"
      }
    ],
    "sys_tags": [
      {
        "key": "key",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "key",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "query": {
    "limit": 10,
    "offset": 10
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListGcnResourceByTag/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Instance ID.
  resources.[N].resource_detail
    object    Resource details.
  resources.[N].tags.[N].key
    string    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  resources.[N].tags.[N].value
    string    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
  resources.[N].sys_tags.[N].key
    string    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  resources.[N].sys_tags.[N].value
    string    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
  resources.[N].resource_name
    string    Instance name.
  total_count
    integer    The number of resources in the list.
```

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
