# ShowTags

This API is used to query the tags of an instance by its instance ID.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud DCS ShowTags --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Tag key.
     - This field cannot be left blank.
     - The key value of a resource must be unique.
     - The tag key can contain a maximum of 36 characters.
     - The tag key must be unique and cannot be empty.
  tags.[N].value
    string    Tag value.
     - This parameter is mandatory when **action** is set to **create** and is optional when **action** is set to **delete**.
     - The tag value can contain a maximum of 43 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": 1,
      "value": "a"
    },
    {
      "key": 2,
      "value": "b"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
