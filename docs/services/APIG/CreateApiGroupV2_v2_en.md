# CreateApiGroupV2

This API is used to create an API group. An API group is an API management unit and the entry to a service. A subdomain name is returned as the access entry when an API group is created. APIs in an API group should be correlated with each other.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/api-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --name
    required    string    body    API group name.
    
    The value can contain 3 to 255 characters, including letters, digits, and special characters (-_./():). It must start with a letter or digit.
  --remark
    optional    string    body    API group description.
  --roma_app_id
    optional    string    body    ID of the integration application to which the API group belongs.
    
    This parameter is required when the group version is V2.
    
    Currently, this parameter is not supported.
  --version
    optional    string    body    Group version.
    - V1: global group
    - V2: application-level group
    This parameter is not supported currently.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG CreateApiGroupV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG CreateApiGroupV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "name": "api_group_001",
    "remark": "Group 1",
    "roma_app_id": "string",
    "version": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG CreateApiGroupV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  id
    string    ID.
  name
    string    API group name.
  on_sell_status
    integer    Indicates whether the API group has been listed on KooGallery.
    - 1: listed
    - 2: not listed
    - 3: under review
    
    [Not supported currently.](tag:cmcc,ctc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,hws_hk,srg,ax)
  register_time
    string    Creation time.
  sl_domain
    string    Subdomain name that APIG automatically allocates to the API group.
  sl_domain_access_enabled
    boolean    Whether the debugging domain name is accessible. Options: true and false.
  status
    integer    Status.
      - 1: valid
  update_time
    string    Last modification time.
  url_domains.[N].cname_status
    integer    CNAME resolution status of the domain name.
    - 1: not resolved
    - 2: resolving
    - 3: resolved
    - 4: resolution failed
  url_domains.[N].domain
    string    Domain name.
  url_domains.[N].id
    string    Domain ID.
  url_domains.[N].ingress_http_port
    integer    Inbound HTTP port bound to the domain name. -1 indicates that no port is available and the protocol is not supported. In this case, you can use the default port 80. Other valid ports must be included in the HTTP inbound ports of the gateway. The value ranges from 1024 to 49151. 
    
    When creating a domain name, if this parameter is not set, the default port 80 is used. If this parameter is set, https_port must be set. If both http_port and https_port need to use the default port, leave both parameters blank. 
    
    If this parameter is not specified when you modify the domain name, the port number remains unchanged.
  url_domains.[N].ingress_https_port
    integer    Inbound HTTPS port bound to the domain name. -1 indicates that no port is available and the protocol is not supported. In this case, you can use the default port 443. Other valid ports must be included in the HTTPS inbound ports of the gateway. The value ranges from 1024 to 49151. 
    
    When creating a domain name, if this parameter is not set, the default port 443 is used. If this parameter is set, http_port must be set. If both http_port and https_port need to use the default port, leave both parameters blank. 
    
    If this parameter is not specified when you modify the domain name, the port number remains unchanged.
  url_domains.[N].is_has_trusted_root_ca
    boolean    Whether a trusted root certificate (CA) exists. This parameter is true only when all certificates bound to the domain name have a trusted root CA.
  url_domains.[N].min_ssl_version
    string    Minimum SSL version. TLS 1.1 and TLS 1.2 are supported.
  url_domains.[N].ssl_id
    string    SSL certificate ID. This field displays the corresponding RSA certificate ID when the bound certificate is of RSA type.
  url_domains.[N].ssl_infos.[N].algorithm_type
    string    Certificate algorithm type:
    - RSA
    - ECC
    - SM2
  url_domains.[N].ssl_infos.[N].is_has_trusted_root_ca
    boolean    Whether a trusted root certificate (CA) exists. The value is true if trusted_root_ca exists in the bound certificate.
  url_domains.[N].ssl_infos.[N].ssl_id
    string    SSL certificate ID.
  url_domains.[N].ssl_infos.[N].ssl_name
    string    SSL certificate name.
  url_domains.[N].ssl_infos.[N].type
    integer    Certificate scope:
    - 1: current gateway
    - 2: global
  url_domains.[N].ssl_name
    string    SSL certificate name. This field displays the corresponding RSA certificate name when the bound certificate is of RSA type.
  url_domains.[N].verified_client_certificate_enabled
    boolean    Whether to enable client certificate verification. This parameter is available only when a certificate is bound. It is enabled by default if trusted_root_ca exists, and disabled if trusted_root_ca does not exist.
  call_limits
    integer    Total number of times all APIs in the API group can be accessed. Consider the payload capacity of the backend service when setting this parameter. By default, there is no limit on the number of API calls.
    
    Currently, this parameter is not supported.
  is_default
    integer    Indicates whether the API group is the default group.
  remark
    string    Description.
  roma_app_id
    string    ID of the integration application to which the API group belongs.
    
    This parameter is required when the group version is V2.
    
    Currently, this parameter is not supported.
  roma_app_name
    string    Name of the integration application to which the API group belongs.
    
    Currently, this parameter is not supported.
  sl_domains.[N]
    array<string>    Automatically allocated subdomain names.
  time_interval
    integer    Period of time for limiting the number of API calls.
    
    Currently, this parameter is not supported.
  time_unit
    string    Time unit for limiting the number of API calls.
    
    Currently, this parameter is not supported.
  version
    string    Group version.
    - V1: global group
    - V2: application-level group
    This parameter is not supported currently.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "id": "c77f5e81d9cb4424bf704ef2b0ac7600",
  "is_default": 2,
  "name": "api_group_001",
  "on_sell_status": 2,
  "register_time": "2020-07-31T06:55:55.383169068Z",
  "remark": "API group 1",
  "sl_domain": "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
  "sl_domain_access_enabled": true,
  "sl_domains": [
    "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
    "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.cn"
  ],
  "status": 1,
  "update_time": "2020-07-31T06:55:55.383169299Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
