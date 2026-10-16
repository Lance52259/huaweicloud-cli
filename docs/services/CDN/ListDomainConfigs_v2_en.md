# ListDomainConfigs

This API is used to query basic information about a domain name, including the CNAME resolution status and whether the domain supports configuration replication.
- A single tenant can call this API five times per second.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/configuration/domains`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --item
    required    string    query    **Definition**
    Data type to be queried.
    **Constraints**
    N/A
    **Range**
    - **cname_status**: CNAME resolution status of the domain name.
    - **copy**: domain names that support configuration replication under an account.
    
    **Default Value**
    N/A
  --domain_names
    optional    string    query    **Definition**
    Domain name.
    >-
     - Use commas (,) to separate multiple domain names.
     - This parameter is mandatory when the CNAME resolution status is queried.
    
    **Constraints**
    You can query only domain names that have been added to CDN.
    **Range**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID. Obtain the enterprise project ID by calling the ListEnterpriseProject API of EPS.
    **Constraints**
    This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CDN ListDomainConfigs/v2 --cli-profile=profileName --item=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cname_status": [
    {
      "domain_name": "www.example.com",
      "status": 0
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
