# CreateFactoryPendingItemsPackage

This API is used to release a package.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/factory/pending-items/package`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --apply_user_id
    required    string    body    The publish package id can be obtained from the interface for querying the list of packages to be published.
  --approver_ids.[N]
    required    array<string>    body    The approver ID can be obtained through the management center -> query space user information interface, and has administrator or deployer privileges.
  --package_name
    required    string    body    Publish package name
  --pending_item_list.[N]
    required    array<string>    body    The ID of the package to be published can be obtained from the interface for querying the list of packages to be published.
```

## Examples

1. Run `hcloud DataArtsStudio CreateFactoryPendingItemsPackage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateFactoryPendingItemsPackage --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "apply_user_id": "value",
    "approver_ids": [
      {}
    ],
    "package_name": "value",
    "pending_item_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateFactoryPendingItemsPackage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  package_name
    string    Publish package name
  release_package_id
    string    Publish package id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "package_name": "job_0948_20250513112100444444",
  "release_package_id": "13"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.3051",
  "error_msg": "The request parameter is invalid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
