# ShowDomainsStatuses

This API is used to query the status of other tenants in cross-tenant scenarios.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `POST /v1/domain/domains-statuses`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_ids
    optional    string    body    **Definition**: 
    A collection of tenant IDs.
    **Constraints**: 
    N/A.
    **Range**: 
    N/A.
```

## Examples

```bash
hcloud CodeArtsBuild ShowDomainsStatuses --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].service_name
    string    **Definition**: 
    Service name.
    **Constraints**: 
    N/A.
    **Range**: 
    Default value: CodeCI
  result.[N].domain_id
    string    **Definition**: 
    Tenant ID.
    **Constraints**: 
    N/A.
    **Range**: 
    N/A.
  result.[N].domain_name
    string    **Definition**: 
    Tenant name.
    **Constraints**: 
    N/A.
    **Range**: 
    N/A.
  result.[N].free_quota
    boolean    **Definition**: 
    freeQuota。
    **Constraints**: 
    N/A.
    **Range**: 
    true or false
  result.[N].free_package_quota
    boolean    **Definition**: 
    freePackageQuota。
    **Constraints**: 
    N/A.
    **Range**: 
    true or false
  result.[N].status
    integer    **Definition**: 
    Status.
    **Constraints**: 
    N/A.
    **Range**: 
    N/A.
  result.[N].is_federation
    integer    **Definition**: 
    isFederation.
    **Constraints**: 
    N/A.
    **Range**: 
    N/A.
  result.[N].is_whitelist
    integer    **Definition**: 
    Whitelisted or not.
    **Constraints**: 
    N/A.
    **Range**: 
    N/A.
  result.[N].region
    string    **Definition**: 
    Region.
    **Constraints**: 
    N/A.
    **Range**: 
    N/A.
  result.[N].package_type
    string    **Definition**: 
    Package type.
    **Constraints**: 
    N/A.
    **Range**: 
    N/A.
  result.[N].domain_type
    integer    **Definition**: 
    Tenant type.
    **Constraints**: 
    N/A.
    **Range**: 
    N/A.
  result.[N].domain_business_type
    string    **Definition**: 
    Tenant service type.
    **Constraints**: 
    N/A.
    **Range**: 
    N/A.
  result.[N].domain_malicious_docker_args
    string    **Definition**: 
    domainMaliciousDockerArgs。
    **Constraints**: 
    N/A.
    **Range**: 
    N/A.
  result.[N].allow_custom_env
    integer    **Definition**: 
    Allowed number of custom environments.
    **Constraints**: 
    N/A.
    **Range**: 
    N/A.
  result.[N].spec_threshold
    string    **Definition**: 
    Default acceleration threshold injection.
    **Constraints**: 
    N/A.
    **Range**: 
    N/A.
  error
    string    Returned error message.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": [
    {
      "allow_custom_env": 1,
      "domain_business_type": "NORMAL",
      "domain_id": "82a38fff58f84bb4a39566235f2c14a3",
      "domain_malicious_docker_args": null,
      "domain_name": "devcloud_codeci_02",
      "domain_type": 1,
      "free_package_quota": false,
      "free_quota": true,
      "is_federation": 0,
      "is_whitelist": 0,
      "package_type": "CODEARTS_FREE",
      "region": "cn-north-7",
      "service_name": "CodeCI",
      "spec_threshold": "[{\"spec\":\"cbhost-X86-16U64G\",\"threshold\":1000}, {\"spec\":\"cbhost-ARM-16U64G\"}]",
      "status": 1
    },
    {
      "allow_custom_env": 1,
      "domain_business_type": "NORMAL",
      "domain_id": "60021bab32fd450aa2cb89226f425e06",
      "domain_malicious_docker_args": null,
      "domain_name": "devcloud_codeci_01",
      "domain_type": 1,
      "free_package_quota": false,
      "free_quota": false,
      "is_federation": 1,
      "is_whitelist": 0,
      "package_type": "CODEARTS_BASIC",
      "region": "cn-north-7",
      "service_name": "CodeCI",
      "spec_threshold": "[{\"spec\":\"cbhost-X86-16U64G\",\"threshold\":1000}, {\"spec\":\"cbhost-ARM-16U64G\"}]",
      "status": 1
    }
  ],
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
