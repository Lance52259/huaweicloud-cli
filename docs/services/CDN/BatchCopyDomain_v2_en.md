# BatchCopyDomain

"This API is used to copy the configuration of a domain name to other domain names."
 > "This API is used to copy the configuration of an acceleration domain name to other domain names in batches."

- Service: CDN (CDN)
- API Version: v2
- Request: `POST /v1.0/cdn/configuration/domains/batch-copy`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --configs.config_list.[N]
    required    array<string>    body    Configuration items to be copied. Multiple configuration items are separated by commas (,). The following configuration items can be copied:
    - **originRequestHeader** (content retrieval request headers)
    - **httpResponseHeader** (HTTP headers)
    - **cacheUrlParamsConfig** (URL parameter filtering)
    - **urlAuth** (URL authentication)
    - **userAgentBlackAndWhiteList** (User-Agent blacklist or whitelist)
    - **ipv6Accelerate** (IPv6 status)
    - **rangeStatus** (Range-based retrieval)
    - **cacheRules** (cache rules)
    - **followOrigin** (origin cache control)
    - **privateBucketRetrieval** (private bucket retrieval)
    - **follow302Status** (redirect retrieval)
    - **sources** (origin server)
    - **compress** (smart compression)
    - **referer** (referer validation)
    - **ipBlackAndWhiteList** (IP address blacklist or whitelist)
  --configs.source_domain
    required    string    body    Source domain name.
  --configs.target_domain
    required    string    body    List of target domain names. Multiple domain names are separated by commas (,). Up to 10 domain names are supported.
```

## Examples

1. Run `hcloud CDN BatchCopyDomain/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN BatchCopyDomain/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "configs": {
      "config_list": [
        {}
      ],
      "source_domain": "value",
      "target_domain": "value"
    }
  }
}
```

```bash
hcloud CDN BatchCopyDomain/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
### Error response example (HTTP default)

```json
{
  "error": {
    "error_code": "CDN.0002",
    "error_msg": "Unauthorized"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
