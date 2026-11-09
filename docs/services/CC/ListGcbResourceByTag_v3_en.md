# ListGcbResourceByTag

This API is used to query the list of global connection bandwidths in an account.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/gcb/resource-instances/filter`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    Number of records to be queried.
  --offset
    optional    integer    query    Index offset.
  --matches.[N].key
    optional    string    body    Tag key, Currently, only **resource_name** is supported. Other **key** values will be available later.
  --matches.[N].value
    optional    string    body    Tag value.
  --not_tags.[N].key
    optional    string    body    Tag key.
  --not_tags.[N].values.[N]
    optional    array<string>    body    List of tag values.
  --not_tags_any.[N].key
    optional    string    body    Tag key.
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    List of tag values.
  --request_id
    optional    string    body    Request ID.
  --tags.[N].key
    optional    string    body    Tag key.
  --tags.[N].values.[N]
    optional    array<string>    body    List of tag values.
  --tags_any.[N].key
    optional    string    body    Tag key.
  --tags_any.[N].values.[N]
    optional    array<string>    body    List of tag values.
  --without_any_tag
    optional    boolean    body    If this parameter is set to true, all resources without tags are queried. In this case, the **tags**, **tags_any**, **not_tags**, and **not_tags_any** fields are not required.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListGcbResourceByTag/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListGcbResourceByTag/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "matches": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "not_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "request_id": "d6bf8eeb1f2b6e503e88f3dc3024c7e7",
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListGcbResourceByTag/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Resource ID.
  resources.[N].tags.[N].key
    string    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  resources.[N].tags.[N].value
    string    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
  resources.[N].resource_name
    string    Resource name. This parameter is an empty string by default if there is no resource name.
  total_count
    integer    Total records.
  request_id
    string    Request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "e3371202-7e85-4c16-bb4b-4e3c092734f7",
  "resources": [
    {
      "resource_id": "cb9d7ead-834a-4275-93e1-217f79df9dc1",
      "resource_name": "test",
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
