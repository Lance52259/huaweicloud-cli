# ShowDomainKeyChain

Queries the URL validation configuration of a specified domain name.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/guard/key-chain`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ShowDomainKeyChain/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ShowDomainKeyChain/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ShowDomainKeyChain/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  key
    string    URL validation value, which consists of 32 characters, including uppercase letters, lowercase letters, and digits. The value cannot contain only digits or letters.
  auth_type
    string    Signing method. The options are as follows:
    - **d_sha256**: signing method D, which uses the HMAC-SHA256 algorithm. This method is recommended.
    - **c_aes**: signing method C, which uses the symmetric encryption algorithm
    - **b_md5**: signing method B, which uses the MD5 algorithm
    - **a_md5**: signing method A, which uses the MD5 algorithm
    
    > Signing methods A, B, and C have security risks. Signing method D is more secure and recommended.
  timeout
    integer    Timeout interval of URL validation.
    
    Value range: [60, 2,592,000], that is, 1 minute to 30 days
    
    Unit: second
    
    Maximum difference between the request time carried in the authentication information and the time when Live receives the request. This parameter is used to check whether the Live ingest URL or streaming URL has expired.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auth_type": "d_sha256",
  "key": "IbBIzklRGCyMEd18oPV9sxAuuwNIzT81",
  "timeout": 3600
}
```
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
