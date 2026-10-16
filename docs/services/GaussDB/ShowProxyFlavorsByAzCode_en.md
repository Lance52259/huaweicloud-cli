# ShowProxyFlavorsByAzCode

This API is used to query proxy instance specifications by AZ code.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/proxy/flavors`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --az_codes
    required    string    query    **Definition**
    
    AZ.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --proxy_engine_name
    required    string    query    **Definition**
    
    Proxy engine name.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    taurusproxy
    
    **Default Value**
    
    N/A
```

## Examples

```bash
hcloud GaussDB ShowProxyFlavorsByAzCode --cli-profile=profileName --project_id=value --az_codes=value --proxy_engine_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  proxy_flavor_groups.[N].group_type
    string    **Definition**
    
    Specification group type.
    
    **Range**
    
    N/A
  proxy_flavor_groups.[N].proxy_flavors.[N].id
    string    **Definition**
    
    Specification ID.
    
    **Range**
    
    N/A
  proxy_flavor_groups.[N].proxy_flavors.[N].spec_code
    string    **Definition**
    
    Specification code.
    
    **Range**
    
    N/A
  proxy_flavor_groups.[N].proxy_flavors.[N].vcpus
    string    **Definition**
    
    Number of vCPUs.
    
    **Range**
    
    N/A
  proxy_flavor_groups.[N].proxy_flavors.[N].ram
    string    **Definition**
    
    Memory.
    
    **Range**
    
    N/A
  proxy_flavor_groups.[N].proxy_flavors.[N].db_type
    string    **Definition**
    
    Database type.
    
    **Range**
    
    N/A
  proxy_flavor_groups.[N].proxy_flavors.[N].az_status
    object    **Definition**
    
    AZ status.
  proxy_flavor_groups.[N].proxy_flavors.[N].supported_ipv6
    boolean    **Definition**
    
    Whether IPv6 is supported.
    
    **Range**
    
    - **true**: IPv6 is supported.
    - **false**: IPv6 is not supported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "proxy_flavor_groups": [
    {
      "group_type": "x86",
      "proxy_flavors": [
        {
          "az_status": {
            "cn-north-7c": "normal"
          },
          "db_type": "Proxy",
          "id": "2058dfba-58aa-4869-833b-8a0717c7d06f",
          "ram": "4",
          "spec_code": "gaussdb.proxy.large.x86.2",
          "supported_ipv6": false,
          "vcpus": "2"
        },
        {
          "az_status": {
            "cn-north-7c": "normal"
          },
          "db_type": "Proxy",
          "id": "ad903fda-ee54-4ad6-87e6-23000c21de78",
          "ram": "8",
          "spec_code": "gaussdb.proxy.xlarge.x86.2",
          "supported_ipv6": false,
          "vcpus": "4"
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
