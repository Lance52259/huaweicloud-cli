# ListSwitchConfigInfo

This API is used to obtain the switch control information list of the current version.

- Service: CBH (CBH)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cbs/feature/config`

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
hcloud CBH ListSwitchConfigInfo/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  switch_info.is_support_unibuy
    boolean    Whether unibuy is supported.
    - **true**: yes
    - **false**: no
  switch_info.is_support_float_ipv6
    boolean    Whether floating IPv6 addresses are supported.
    - **true**: yes
    - **false**: no
  switch_info.is_support_admin_login
    boolean    Whether administrator login is supported.
    - **true**: yes
    - **false**: no
  switch_info.is_support_update_ha
    boolean    Whether HA update is supported.
    - **true**: yes
    - **false**: no
  switch_info.is_support_tms
    boolean    Whether TMS is supported.
    - **true**: yes
    - **false**: no
  switch_info.is_support_eps
    boolean    Whether EPS is supported.
    - **true**: yes
    - **false**: no
  switch_info.is_support_iam_login
    boolean    Whether IAM login is supported.
    - **true**: yes
    - **false**: no
  switch_info.is_support_ipv6
    boolean    Whether IPv6 is supported.
    - **true**: yes
    - **false**: no
  switch_info.is_support_ha
    boolean    Whether HA is supported.
    - **true**: yes
    - **false**: no
  switch_info.is_support_reset
    boolean    Whether resetting is supported.
    - **true**: yes
    - **false**: no
  switch_info.is_support_upgrade_instance
    boolean    Whether the instance can be upgraded.
    - **true**: yes
    - **false**: no
  switch_info.is_support_change_security_group
    boolean    Whether security groups can be changed.
    - **true**: yes
    - **false**: no
  switch_info.is_support_manually_ip
    boolean    Whether the IP address can be manually configured.
    - **true**: yes
    - **false**: no
  switch_info.is_support_capacity_expantion
    boolean    Whether the capacity can be expanded.
    - **true**: yes
    - **false**: no
  switch_info.is_support_ha_expantion
    boolean    Whether HA expansion is supported.
    - **true**: yes
    - **false**: no
  switch_info.is_support_agency_authorize
    boolean    Whether the proxy authorization is supported.
    - **true**: yes
    - **false**: no
  switch_info.is_support_change_vpc
    boolean    Whether the VPC can be changed.
    - **true**: yes
    - **false**: no
  switch_info.is_support_cluster
    boolean    Whether clusters are supported.
    - **true**: yes
    - **false**: no
  switch_info.is_support_ondemand
    boolean    Whether pay-per-use is supported.
    - **true**: yes
    - **false**: no
  switch_info.is_support_period
    boolean    Whether monthly/yearly subscription is supported.
    - **true**: yes
    - **false**: no
  version_info.require_eip
    string    EIP-enabled instance versions supported.
  version_info.iam_login
    string    Instance versions that support IAM login.
  version_info.admin_login
    string    Instance versions that support administrator login.
  version_info.float_ipv6
    string    Instance versions that support floating IPv6 addresses are supported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"\"switch_info:\n   is_support_unibuy: false\n   is_support_float_ipv6: true\n   is_support_admin_login: true\n   is_support_update_ha: true\n   is_support_tms: true\n   is_support_eps: true\n   is_support_iam_login: true\n   is_support_ipv6: true\n   is_support_ha: true\n   is_support_reset: true\n   is_support_upgrade_instance: true\n   is_support_change_security_group: true\n   is_support_manually_ip: true\n   is_support_capacity_expantion: true\n   is_support_ha_expantion: true\n   is_support_agency_authorize: true\n   is_support_change_vpc: true\n   is_support_cluster: true\n   is_support_ondemand: false\n   is_support_period: true\n version_info:\n   require_eip: 3.3.2.0\n   iam_login: 3.3.44.0\n   admin_login: 3.3.52.1\n   float_ipv6: 3.3.56.0\n \""
```
### Error response example (HTTP 400)

```json
{
  "description": "Incorrect request parameters.",
  "error_code": 400
}
```
### Error response example (HTTP 401)

```json
{
  "description": "Failed to verify the token.",
  "error_code": 401
}
```
### Error response example (HTTP 403)

```json
{
  "description": "Permissions required.",
  "error_code": 403
}
```
### Error response example (HTTP 404)

```json
{
  "description": "Not CBH instances found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
