# ListResourceInstances

This API is used to query the list of resource instances by resource type and tag.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `POST /v1/organizations/{{resource_type}}/resource-instances/filter`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_type
    required    string    path    Resource type. It can be organizations:policies, organizations:ous, organizations:accounts, or organizations:roots.
  --limit
    optional    integer    query    Maximum number of results on a page.
  --offset
    optional    string    query    Pagination marker.
  --matches.[N].key
    optional    string    body    Key. The value can be policy, organizational-unit, or account.
  --matches.[N].value
    optional    string    body    Value. Each value can contain a maximum of 255 Unicode characters.
  --tags.[N].key
    optional    string    body    Key. Each tag key can contain a maximum of 127 Unicode characters and cannot be left blank.
  --tags.[N].values.[N]
    optional    array<string>    body    List of values. Each value can contain a maximum of 255 Unicode characters.
  --without_any_tag
    optional    boolean    body    If this parameter is set to true, all resources without tags are queried.
```

## Examples

1. Run `hcloud Organizations ListResourceInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations ListResourceInstances --skeleton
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
  "path": {
    "resource_type": "value"
  },
  "query": {
    "limit": 1,
    "offset": "value"
  }
}
```

```bash
hcloud Organizations ListResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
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
      "resource_id": "string",
      "resource_name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    }
  ],
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
