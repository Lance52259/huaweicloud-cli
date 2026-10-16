# ListInstanceStatistics

Get Instance Statistics

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
```

## Examples

```bash
hcloud SWR ListInstanceStatistics --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  storage_used
    integer    Used storage space
  total_namespace_count
    integer    Total number of namespaces
  total_image_count
    integer    Total number of images
  namespace_quota
    integer    Namespace quota
  image_repo_quota
    integer    Image repository quota
  replica_policy_quota
    integer    Image synchronization policy quota
  retention_policy_quota
    integer    Image aging policy quota
  notify_policy_quota
    integer    Trigger policy quota
  replica_registry_quota
    integer    Target repository quota for image synchronization
  sign_policy_quota
    integer    Image signing policy quota
  replica_policy_count
    integer    Total number of image synchronization policies
  retention_policy_count
    integer    Total number of image aging policies
  notify_policy_count
    integer    Total number of trigger policies
  replica_registry_count
    integer    Total number of target repositories for image synchronization
  intranet_endpoint_quota
    integer    Quota for intranet access control
  intranet_endpoint_count
    integer    Total number of intranet access controls
  long_term_quota
    integer    Quota for long-term login commands
  sign_policy_count
    integer    Total number of image signing policies
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "image_repo_quota": 5000,
  "intranet_endpoint_count": 50,
  "intranet_endpoint_quota": 100,
  "long_term_quota": 500,
  "namespace_quota": 10000,
  "notify_policy_count": 2,
  "notify_policy_quota": 5,
  "replica_policy_count": 10,
  "replica_policy_quota": 20,
  "replica_registry_count": 1,
  "replica_registry_quota": 2,
  "retention_policy_count": 5,
  "retention_policy_quota": 10,
  "sign_policy_count": 5,
  "sign_policy_quota": 10,
  "storage_used": 1073741824,
  "total_image_count": 100,
  "total_namespace_count": 10
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
