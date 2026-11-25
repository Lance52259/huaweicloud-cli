# BatchCopyDomain

"This API is used to copy the configuration of a domain name to other domain names."
 > "This API is used to copy the configuration of an acceleration domain name to other domain names in batches."

- Service: CDN (CDN)
- API Version: v2
- Request: `POST /v1.0/cdn/configuration/domains/batch-copy`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --configs.config_list.[N]
    required    array<string>    body    **Definition**
    Configuration items of the source domain name to be copied.
    **Constraints**
    Multiple configuration items are separated with commas (,).
    **Range**
    - **origin_request_header**: origin request headers
    - **http_response_header**: HTTP headers
    - **url_auth**: token authentication
    - **user_agent_black_and_white_list**: User-Agent blacklist or whitelist
    - **ipv6_accelerate**: IPv6
    - **range_status**: range requests
    - **cache_rules**: cache rules
    - **follow_302_status**: redirect from origin
    - **sources**: origin server
    - **compress**: smart compression
    - **referer**: referer validation
    - **ip_black_and_white_list**: IP address blacklist or whitelist
    - **browser_cacheRules**: browser cache TTL
    - **cache_valid_error_code**: status code TTL
    - **access_area_filter**: geo-blocking
    - **http2_status**: HTTP/2
    - **ocsp_stapling_status**: OCSP stapling
    - **force_redirect**: force redirect
    - **https_tls_version**: TLS versions and cipher suites
    - **rules**: rules engine
    - **error_code_redirect_rules**: custom error pages
    
    **Default Value**
    N/A
  --configs.source_domain
    required    string    body    **Definition**
    Source domain name to share its configuration with the target domain names.
    **Constraints**
    This function is available for unbanned domain names in the enabled, disabled, or rejected state.
    **Range**
    N/A
    **Default Value**
    N/A
  --configs.target_domain
    required    string    body    **Definition**
    One or more target domain names, that is, the domain names that need to copy configuration from another domain name.
    **Constraints**
    - Separate domain names by commas (,).
    - Add up to 10 domain names.
    - This function is available for unbanned and unlocked domain names in the enabled, disabled, or rejected state.
    
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN BatchCopyDomain/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN BatchCopyDomain/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "configs": {
      "config_list": [
        {}
      ],
      "source_domain": "www.source.com",
      "target_domain": "www.target1.com,www.target2.com,www.target3.com"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN BatchCopyDomain/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].reason
    string    Failure cause. This parameter is unavailable when the response is successful.
  result.[N].status
    string    Batch operation result. Possible values:
    - **success**
    - **fail**
  result.[N].domain_name
    string    Domain name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "domain_name": "www.target1.com",
      "reason": "This operation is not supported for the domain name in the current state.",
      "status": "fail"
    },
    {
      "domain_name": "www.target2.com",
      "reason": "This operation is not supported for the domain name in the current state.",
      "status": "fail"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
