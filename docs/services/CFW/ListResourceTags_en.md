# ListResourceTags

This API is used to query resource tag information.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v2/{{project_id}}/cfw-cfw/{{fw_instance_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    path    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
```

## Examples

```bash
hcloud CFW ListResourceTags --cli-profile=profileName --project_id=value --fw_instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    -
  sys_tags.[N].key
    string    **Definition**
    Tag key.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  sys_tags.[N].value
    string    **Definition**
    Tag value.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  sys_tags.[N].update_time
    string    **Definition**
    Tag update time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  tags.[N].key
    string    **Definition**
    Tag key.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  tags.[N].value
    string    **Definition**
    Tag value.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  tags.[N].update_time
    string    **Definition**
    Tag update time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "test",
      "value": "1"
    },
    {
      "key": "tag_zjw-1",
      "value": "1"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
