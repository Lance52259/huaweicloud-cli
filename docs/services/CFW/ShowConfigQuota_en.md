# ShowConfigQuota

This API is used to query firewall quota information.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v2/{{project_id}}/cfw/{{fw_instance_id}}/quota`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    path    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --config_type
    required    string    query    **Definition**
    Firewall quota type.
    **Constraints**
    N/A
    **Range**
    **ACL**: ACL rule quota
    **DNS_DOMAIN_SET**: network domain name group quota
    **DOMAIN**: domain name group member quota
    **DOMAIN_DEVICE**: domain name device quota
    **DNS_DOMAIN_SET_PARSE_IP**: IP address quota in network domain name groups
    **APPLICATION_DOMAIN_SET**: application domain name group quota
    **APPLICATION_DOMAIN_SET_ITEM**: application domain name group member quota
    **APPLICATION_DOMAIN_SET_ITEM_DEVICE**: device quota in application domain name group
    **ADDR_SET**: address group quota
    **ADDR_SET_ITEM**: IP address member quota in address groups
    **ADDR_SET_ITEM_DEVICE**: IP address device quota in address groups
    **SERV_SET**: service group quota
    **SERV_SET_ITEM**: service member quota in service groups
    **SERV_SET_ITEM_DEVICE**: service device quota in service groups
    **BLACKLIST**: blacklist quota
    **WHITELIST**: whitelist quota
    **PRIVATE_NETWORK_SEGMENT**: private network CIDR block quota
    **Default Value**
    N/A
  --set_id
    optional    string    query    **Definition**
    Group ID, which is mandatory for querying the address quota of IP address groups, the domain name quota of domain name groups, or the member quota of service groups. The address group ID can be obtained by calling the API for querying the address group list. The domain name group ID can be obtained by calling the API for querying the domain name group list. The service group ID can be obtained by calling the API for querying the service group list. The ID is the value of the **data.records.set_id** in the return value. (The period [.] is used to separate different levels of objects.)
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CFW ShowConfigQuota --cli-profile=profileName --project_id=value --fw_instance_id=value --config_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.item_info.max_quota
    integer    **Definition**
    Maximum quotas.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.item_info.used_quota
    integer    **Definition**
    Used quotas.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.item_info.extras_info.{*}
    string    **Definition**
    Additional parameter, which is used by the ACL and network domain name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.max_quota
    integer    **Definition**
    Maximum quota of firewall members.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.quota_type
    string    **Definition**
    Type of the firewall member quota.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.used_quota
    integer    **Definition**
    Used quotas.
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
  "data": {
    "item_info": {
      "max_quota": 30001,
      "used_quota": 97
    },
    "max_quota": 3801,
    "quota_type": "ADDR_SET",
    "used_quota": 4
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
