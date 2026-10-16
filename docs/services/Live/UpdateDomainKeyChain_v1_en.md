# UpdateDomainKeyChain

Updates the URL validation configuration of a specified domain name.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/guard/key-chain`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Access-Control-Allow-External
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-External** must be carried to access the service.
  --Access-Control-Allow-Internal
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-Internal** must be carried to access the service.
  --X-Project-Id
    optional    string    header    Project ID. This parameter is mandatory for AK/SK authentication.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --domain
    required    string    query    Domain names, including the ingest domain name and streaming domain name.
  --auth_type
    required    string    body    Signing method. The options are as follows:
    - **d_sha256**: signing method D, which uses the HMAC-SHA256 algorithm. This method is recommended.
    - **c_aes**: signing method C, which uses the symmetric encryption algorithm
    - **b_md5**: signing method B, which uses the MD5 algorithm
    - **a_md5**: signing method A, which uses the MD5 algorithm
    
    > Signing methods A, B, and C have security risks. Signing method D is more secure and recommended.
  --key
    required    string    body    URL validation value, which consists of 32 characters, including uppercase letters, lowercase letters, and digits. The value cannot contain only digits or letters.
  --timeout
    required    integer    body    Timeout interval of URL validation.
    
    Value range: [60, 2,592,000], that is, 1 minute to 30 days
    
    Unit: second
    
    Maximum difference between the request time carried in the authentication information and the time when Live receives the request. This parameter is used to check whether the Live ingest URL or streaming URL has expired.
```

## Examples

1. Run `hcloud Live UpdateDomainKeyChain/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live UpdateDomainKeyChain/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "auth_type": "value",
    "key": "value",
    "timeout": 1
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value"
  }
}
```

```bash
hcloud Live UpdateDomainKeyChain/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "LIVE.100011003",
  "error_msg": "Unauthorized access to the interface, please contact the main account administrator to open the interface permissions"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "LIVE.103011019",
  "error_msg": "The resource to access is not exists"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LIVE.100011005",
  "error_msg": "Server internal error, please try again later or contact customer service staff to help solve"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
