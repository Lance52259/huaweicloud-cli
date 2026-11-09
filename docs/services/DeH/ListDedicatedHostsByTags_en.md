# ListDedicatedHostsByTags

This API is used to filter DeHs by tag and return the list of all tags of a DeH. Tag Management Service (TMS) uses this API to filter the DeHs.

- Service: DeH (DeH)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/dedicated-host-tags/resource_instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    -
  --limit
    optional    integer    body    -
  --matches.[N].key
    optional    string    body    -
  --matches.[N].value
    optional    string    body    -
  --not_tags.[N].key
    optional    string    body    -
  --not_tags.[N].values.[N]
    optional    array<string>    body    -
  --not_tags_any.[N].key
    optional    string    body    -
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    -
  --offset
    optional    integer    body    -
  --tags.[N].key
    optional    string    body    -
  --tags.[N].values.[N]
    optional    array<string>    body    -
  --tags_any.[N].key
    optional    string    body    -
  --tags_any.[N].values.[N]
    optional    array<string>    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DeH ListDedicatedHostsByTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DeH ListDedicatedHostsByTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "filter",
    "limit": 0,
    "matches": [
      {
        "key": "resource_name",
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
    "offset": 0,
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
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DeH ListDedicatedHostsByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    -
  resources.[N].resource_detail
    string    -
  resources.[N].tags.[N].key
    string    -
  resources.[N].tags.[N].value
    string    -
  resources.[N].resource_name
    string    -
  total_count
    integer    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": null,
      "resource_id": "cdfs_cefs_wesas_12_dsad",
      "resource_name": "resouece1",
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
