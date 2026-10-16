# DeleteTag

This API is used to delete a tag.

- Service: CFW (CFW)
- API Version: v1
- Request: `DELETE /v2/{{project_id}}/cfw-cfw/{{fw_instance_id}}/tags/delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    path    **Definition**
    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --tags.[N].key
    optional    string    body    **Definition**
    Tag key.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --tags.[N].update_time
    optional    string    body    **Definition**
    Tag update time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --tags.[N].value
    optional    string    body    **Definition**
    Tag value.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud CFW DeleteTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW DeleteTag --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "update_time": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "fw_instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CFW DeleteTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
