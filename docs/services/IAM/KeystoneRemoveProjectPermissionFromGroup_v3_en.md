# KeystoneRemoveProjectPermissionFromGroup

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to remove the specified permissions of a user group in a region-specific project.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `DELETE /v3/projects/{{project_id}}/groups/{{group_id}}/roles/{{role_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    User group ID. For details about how to obtain a user group ID, see [Obtaining a User Group ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --role_id
    required    string    path    Permission ID. For details about how to obtain a permission ID, see [Obtaining a Permission Name and ID](https://support.huaweicloud.com/en-us/api-iam/iam_10_0001.html).
```

## Examples

```bash
hcloud IAM KeystoneRemoveProjectPermissionFromGroup/v3 --cli-profile=profileName --project_id=value --group_id=value --role_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
