# BatchTagAction

This API is used to add or delete tags of a specified DB instance in batches.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --action
    required    string    body    Action. Value:
    - **create**: Tags are added.
    - **delete**: Tags are deleted.
  --tags.[N].key
    required    string    body    Tag key. It contains a maximum of 36 Unicode characters and cannot be null, an empty string, or a space. 
    Character set: 0-9, A-Z, a-z, hyphens (-), underscores (_), and periods (.).
  --tags.[N].value
    optional    string    body    Tag value. It can contain up to 43 Unicode characters. It cannot be null, an empty string, or spaces.
    Character set: 0-9, A-Z, a-z, hyphens (-), underscores (_), and periods (.).
    - This parameter is mandatory when **action** is set to **create**. 
    - If **action** is set to **delete** and this parameter is specified, data is deleted by key-value. If this parameter is not specified, data is deleted by key.
```

## Examples

1. Run `hcloud GaussDB BatchTagAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB BatchTagAction --skeleton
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
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB BatchTagAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
