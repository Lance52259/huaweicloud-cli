# AssociateDomainV2

A user-defined domain name takes effect only after an A record set has been added. For details, see section "Adding an A Record Set" in the Domain Name Service User Guide.

An API group can be bound with a maximum of five domain names. After you bind a domain name to an API group, APIs in the group can be called using the domain name.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/api-groups/{{group_id}}/domains`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    API group ID.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --ingress_http_port
    optional    integer    body    Inbound HTTP port bound to the domain name. -1 indicates that no port is available and the protocol is not supported. In this case, you can use the default port 80. Other valid ports must be included in the HTTP inbound ports of the gateway. The value ranges from 1024 to 49151. 
    
    When creating a domain name, if this parameter is not set, the default port 80 is used. If this parameter is set, https_port must be set. If both http_port and https_port need to use the default port, leave both parameters blank. 
    
    If this parameter is not specified when you modify the domain name, the port number remains unchanged.
  --ingress_https_port
    optional    integer    body    Inbound HTTPS port bound to the domain name. -1 indicates that no port is available and the protocol is not supported. In this case, you can use the default port 443. Other valid ports must be included in the HTTPS inbound ports of the gateway. The value ranges from 1024 to 49151. 
    
    When creating a domain name, if this parameter is not set, the default port 443 is used. If this parameter is set, http_port must be set. If both http_port and https_port need to use the default port, leave both parameters blank. 
    
    If this parameter is not specified when you modify the domain name, the port number remains unchanged.
  --is_http_redirect_to_https
    optional    boolean    body    Whether to enable HTTP redirection to HTTPS. The value false means disable and true means enable. The default value is false.
  --min_ssl_version
    optional    string    body    Minimum SSL version. TLS 1.1 and TLS 1.2 are supported.
  --url_domain
    optional    string    body    Custom domain name. The value is a string of 0 to 255 characters and must comply with the domain name specifications (matching the regular expression '^(\[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\\.){1,7}[a-zA-Z]{2,64}\\.?$' or '^\[*](\\.\[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?){1,6}\\.[a-zA-Z]{2,64}\\.?$').
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG AssociateDomainV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG AssociateDomainV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ingress_http_port": 8080,
    "ingress_https_port": 8443,
    "is_http_redirect_to_https": true,
    "min_ssl_version": "TLSv1.1",
    "url_domain": "www.company.com"
  },
  "path": {
    "group_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG AssociateDomainV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  id
    string    Domain ID.
  ingress_http_port
    integer    Inbound HTTP port bound to the domain name. -1 indicates that no port is available and the protocol is not supported. In this case, you can use the default port 80. Other valid ports must be included in the HTTP inbound ports of the gateway. The value ranges from 1024 to 49151. 
    
    When creating a domain name, if this parameter is not set, the default port 80 is used. If this parameter is set, https_port must be set. If both http_port and https_port need to use the default port, leave both parameters blank. 
    
    If this parameter is not specified when you modify the domain name, the port number remains unchanged.
  ingress_https_port
    integer    Inbound HTTPS port bound to the domain name. -1 indicates that no port is available and the protocol is not supported. In this case, you can use the default port 443. Other valid ports must be included in the HTTPS inbound ports of the gateway. The value ranges from 1024 to 49151. 
    
    When creating a domain name, if this parameter is not set, the default port 443 is used. If this parameter is set, http_port must be set. If both http_port and https_port need to use the default port, leave both parameters blank. 
    
    If this parameter is not specified when you modify the domain name, the port number remains unchanged.
  is_http_redirect_to_https
    boolean    Whether to enable HTTP redirection to HTTPS. The value false means disable and true means enable. The default value is false.
  min_ssl_version
    string    Minimum SSL version supported.
  status
    integer    CNAME resolution status.
    - 1: not resolved
    - 2: resolving
    - 3: resolved
    - 4: resolution failed
  url_domain
    string    Custom domain name.
  verified_client_certificate_enabled
    boolean    Whether to enable client certificate verification. This parameter is available only when a certificate is bound. It is enabled by default if trusted_root_ca exists, and disabled if trusted_root_ca does not exist.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "id": "c5e0d5ba62a34d26ad5c709ae22c1a17",
  "is_http_redirect_to_https": false,
  "min_ssl_version": "TLSv1.1",
  "status": 3,
  "url_domain": "www.company.com",
  "verified_client_certificate_enabled": false
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2024",
  "error_msg": "Invalid URL domain name"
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
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3001",
  "error_msg": "API group c77f5e81d9cb4424bf704ef2b0ac7600 does not exist"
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
