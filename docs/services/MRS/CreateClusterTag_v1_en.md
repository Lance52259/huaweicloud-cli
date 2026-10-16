# CreateClusterTag

This API is used to add tags to a specified cluster.

A cluster can have a maximum of 10 tags. This API is idempotent. If a tag to be created has the same key as an existing tag, the tag will overwrite the existing one.

- Service: MRS (MRS)
- API Version: v1
- Request: `POST /v1.1/{{project_id}}/clusters/{{cluster_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --tag.key
    required    string    body    Key. - It contains a maximum of 36 Unicode characters and cannot be an empty string.
    - The tag key cannot start or end with spaces or contain non-printable ASCII characters (0–31) and the following special characters: =*<>\,|/
    - The key must be unique for each resource.
  --tag.value
    required    string    body    Value.
    - It contains a maximum of 43 Unicode characters and can be an empty string.
    - The tag value cannot start or end with spaces or contain non-printable ASCII characters (0–31) and the following special characters: =*<>\,|/
```

## Examples

```bash
hcloud MRS CreateClusterTag/v1 --cli-profile=profileName --project_id=value --cluster_id=value --tag.key=value --tag.value=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
