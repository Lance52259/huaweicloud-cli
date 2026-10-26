# ShowCertificateInfo

This API is used to query HTTPS certificate information based on the project ID and domain name.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v2/{{project_id}}/certificates`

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
  --limit
    optional    integer    query    Number of records displayed on each page. Value range: **1** to **100**.
  --offset
    optional    integer    query    Offset where the query starts.
  --play_domain
    optional    string    query    Streaming domain name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ShowCertificateInfo/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ShowCertificateInfo/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "play_domain": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ShowCertificateInfo/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    number    Number of query results.
  certificates_info.[N].play_domain
    string    Streaming domain name.
  certificates_info.[N].project_id
    string    Tenant ID.
  certificates_info.[N].tenant_name
    string    Tenant name.
  certificates_info.[N].start_time
    string    Time when the certificate becomes effective. The value is a UTC time in the format of YYYY-MM-DDTHH:mm:ssZ.
  certificates_info.[N].expire_time
    string    Time when the certificate expires. The value is a UTC time in the format of YYYY-MM-DDTHH:mm:ssZ.
  certificates_info.[N].cert_type
    integer    Certificate type. **1**: SM-series cryptographic certificates; **0**: standard international certificate (default)
  certificates_info.[N].gm_cert_type
    integer    SM-series cryptographic certificate type. **1**: signature certificate; **2**: encryption certificate
  certificates_info.[N].source
    string    Certificate source. **user**: self-owned certificate; **scm**: Huawei Cloud certificate manager
  certificates_info.[N].cert_name
    string    Name of the certificate from SCM. The value is empty for a self-owned certificate.
  certificates_info.[N].cert_id
    string    ID of the certificate from SCM. The value is empty for a self-owned certificate.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificates_info": [
    {
      "expire_time": "2022-04-04T01:34:01Z",
      "play_domain": "play.example.huawei.com",
      "project_id": "70b76xxxxxx34253880af501cdxxxxxx",
      "start_time": "2021-03-03T01:34:01Z",
      "tenant_name": "huaweiTest"
    },
    {
      "expire_time": "2022-05-04T01:34:01Z",
      "play_domain": "play.example.hwcloud.com",
      "project_id": "70b76xxxxxx34253880af505cdxxxxxx",
      "start_time": "2021-02-03T01:34:01Z",
      "tenant_name": "huaweiTest001"
    }
  ],
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal",
  "request_id": "xxxx-xxxx-xxxx-xxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
