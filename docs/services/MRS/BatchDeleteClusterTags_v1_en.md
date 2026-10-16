# BatchDeleteClusterTags

This API is used to batch delete tags from a specified cluster.
A cluster can have a maximum of 10 tags.
This API is idempotent.
- When tags are being deleted and some tags do not exist, the operation is considered successful by default. The character set of the tags will not be checked. A key and a value can respectively contain up to 36 and 43 Unicode characters. The tags structure cannot be missing during deletion. The key cannot be empty or an empty string.

- Service: MRS (MRS)
- API Version: v1
- Request: `POST 01 /v1.1/{{project_id}}/clusters/{{cluster_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details on how to obtain the cluster ID, see [Obtaining the Cluster ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
  --action
    required    string    body    Operation to be performed. The value can be **delete** only.
  --tags.[N].key
    required    string    body    Key. - It contains a maximum of 36 Unicode characters and cannot be an empty string.
    - The tag key cannot start or end with spaces or contain non-printable ASCII characters (0–31) and the following special characters: =*<>\,|/
    - The key must be unique for each resource.
  --tags.[N].value
    required    string    body    Value.
    - It contains a maximum of 43 Unicode characters and can be an empty string.
    - The tag value cannot start or end with spaces or contain non-printable ASCII characters (0–31) and the following special characters: =*<>\,|/
```

## Examples

1. Run `hcloud MRS BatchDeleteClusterTags/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS BatchDeleteClusterTags/v1 --skeleton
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
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MRS BatchDeleteClusterTags/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
