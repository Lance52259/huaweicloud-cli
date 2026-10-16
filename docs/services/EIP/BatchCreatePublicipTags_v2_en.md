# BatchCreatePublicipTags

Create tags for a specified EIP in batches.

- Service: EIP (EIP)
- API Version: v2
- Request: `POST /v2.0/{{project_id}}/publicips/{{publicip_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --publicip_id
    required    string    path    Resource ID
  --action
    required    string    body    Operation
     create: Create
     If action is set to create, the tag value is mandatory.
  --tags.[N].key
    required    string    body    Tag name. The value cannot be left blank, can contain up to 36 characters, including letters, digits, underscores (_), and hyphens (-). Each tag key of a resource must be unique.
  --tags.[N].value
    required    string    body    List of values. The value can contain up to 43 characters, including letters, digits, underscores (_), periods (.), and hyphens (-).
```

## Examples

1. Run `hcloud EIP BatchCreatePublicipTags/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP BatchCreatePublicipTags/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "publicip_id": "value"
  }
}
```

```bash
hcloud EIP BatchCreatePublicipTags/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
