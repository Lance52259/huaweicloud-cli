# BatchCreateOrDeleteTags

This API is used to add or delete tags in batches for a DCS instance.

- Service: DCS (DCS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/dcs/{{instance_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --action
    required    string    body    Operation to be performed. The value can be **create** or **delete**.
  --tags.[N].key
    optional    string    body    Tag key.
     - This field cannot be left blank.
     - The key value of a resource must be unique.
     - The tag key can contain a maximum of 36 characters.
     - The tag key must be unique and cannot be empty.
  --tags.[N].value
    optional    string    body    Tag value.
     - This parameter is mandatory when **action** is set to **create** and is optional when **action** is set to **delete**.
     - The tag value can contain a maximum of 43 characters.
```

## Examples

1. Run `hcloud DCS BatchCreateOrDeleteTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS BatchCreateOrDeleteTags --skeleton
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
hcloud DCS BatchCreateOrDeleteTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
