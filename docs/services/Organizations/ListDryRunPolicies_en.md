# ListDryRunPolicies

This API is used to list all dry-run policies of an organization. If a resource ID (such as an OU ID or account ID) is specified, this API will return a list of policies attached to the resource. It can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/dry-run-policies`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Language of the returned results.
  --attached_entity_id
    optional    string    query    Unique ID of the root, OU, or account.
  --limit
    optional    integer    query    Maximum number of results on a page.
  --marker
    optional    string    query    Pagination marker.
```

## Examples

1. Run `hcloud Organizations ListDryRunPolicies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations ListDryRunPolicies --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "attached_entity_id": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud Organizations ListDryRunPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 100,
    "next_marker": "ou-taowxgy4xbme6m4x3c2iijbxw7yj8fcw"
  },
  "policies": [
    {
      "description": "NFZ",
      "id": "p-M5lVaiMgFXD6Hmq6o4dvqbGk",
      "is_builtin": true,
      "name": "9`P41WII9Yn]",
      "type": "service_control_policy",
      "urn": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
