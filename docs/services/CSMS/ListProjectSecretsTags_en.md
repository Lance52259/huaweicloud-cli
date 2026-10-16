# ListProjectSecretsTags

This API is used to query all secret tags of a user in a specified project.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/csms/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CSMS ListProjectSecretsTags --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    The tag key.
  tags.[N].values.[N]
    array<string>    Indicates the tag value set.
    Constraints: A maximum of 10 values can be contained. Tag values in a tag list must be unique. If the value list is left empty, any tag value can be matched. Multiple values in the tag list are in the OR relationship. If the key meets the requirements, a value in the request is matched.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key1",
      "values": [
        "val1"
      ]
    },
    {
      "key": "key2",
      "values": [
        "val2"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
