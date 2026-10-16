# ListDedicatedHostsByTags

This API is used to filter DeHs by tag and return the list of all tags of a DeH. Tag Management Service (TMS) uses this API to filter the DeHs.

- Service: DeH (DeH)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/dedicated-host-tags/resource_instances/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DeH ListDedicatedHostsByTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DeH ListDedicatedHostsByTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "limit": 1,
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "not_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "offset": 1,
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
      {
        "key": "value",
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

```bash
hcloud DeH ListDedicatedHostsByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
