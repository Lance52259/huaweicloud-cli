# DeletePremiumHost

This API is used to delete a domain name protected with a dedicated WAF instance.

- Service: WAF (WAF)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/premium-waf/host/{{host_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    **Definition**
    Domain name ID, which is obtained by calling the API (ListPremiumHost) for obtaining domain name list in dedicated mode.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
    **Default Value**
    0
  --keepPolicy
    optional    boolean    query    Whether to retain the protection policy. **false**: Do not retain the protection policy of the domain name. **true**: Retain the protection policy of the domain name. This parameter is not required when the protection policy used for the domain name to be deleted is applied to multiple domain names.
```

## Examples

```bash
hcloud WAF DeletePremiumHost --cli-profile=profileName --project_id=value --host_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Domain name ID.
  hostname
    string    Domain name.
  extend.{*}
    string    Extended field, which is used to store some configuration information of the protected domain name.
  region
    string    Region ID. This parameter is carried when a domain name is added to WAF on the management console. This parameter is left blank when a domain name is added to WAF using an API.
  flag.pci_3ds
    string    Whether to enable PCI 3DS compliance check.
     - **true**: enabled
     - **false**: disabled
  flag.pci_dss
    string    Whether to enable PCI DSS compliance check.
     - **true**: enabled
     - **false**: disabled
  flag.cname
    string    **old**: The old CNAME record is used. **new**: The new CNAME record is used.
  flag.is_dual_az
    string    Whether IPv6 is enabled for the domain name.
     - **true**: enabled
     - **false**: disabled
  flag.ipv6
    string    Whether IPv6 is enabled for the domain name.
     - **true**: enabled
     - **false**: disabled
  description
    string    Domain name description.
  policyid
    string    ID of the protection policy initially used for the domain name. You can call the **ListPolicy** API to obtain it.
  protect_status
    integer    **Definition**
    Domain name protection status.
    **Constraints**
    N/A
    **Range**
     - **-1**: WAF protection is bypassed. Requests are directly sent to backend servers without passing through WAF.
     - **0**: WAF protection is suspended. WAF only forwards requests for the domain name but does not detect attacks.
     - **1**: WAF protection is enabled. WAF detects attacks based on the configured policy.
    **Default Value**
    N/A
  access_status
    integer    **Definition**
    Domain name access status.
    **Constraints**
    N/A
    **Range**
    - **0**: Inaccessible
    - **1**: Accessible
    **Default Value**
    N/A
  web_tag
    string    Website name, which is the website name displayed on the domain name details page on the WAF console.
  host_id
    string    Domain name ID, which is the same as the value of **id** and is a redundant field.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_status": 0,
  "description": "",
  "flag": {
    "pci_3ds": "false",
    "pci_dss": "false"
  },
  "hostid": "ee896796e1a84f3f85865ae0853d8974",
  "hostname": "www.demo.com",
  "id": "ee896796e1a84f3f85865ae0853d8974",
  "policyid": "df15d0eb84194950a8fdc615b6c012dc",
  "protect_status": 1,
  "region": "cn-north-4"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
