# ListAttachedDomainsV2

This API is used to query the domain names to which an SSL certificate has been bound.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/certificates/{{certificate_id}}/attached-domains`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --certificate_id
    required    string    path    Certificate ID.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --url_domain
    optional    string    query    Independent domain name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListAttachedDomainsV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListAttachedDomainsV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "certificate_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "url_domain": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListAttachedDomainsV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  bound_domains.[N]
    array<string>    Domain name details, associated certificates, and group information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bound_domains": [
    {
      "api_group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
      "api_group_name": "default",
      "id": "b9be707660c5406394f8973e087bae20",
      "instance_id": "f0fa1789-3b76-433b-a787-9892951c620e",
      "min_ssl_version": "TLSv1.1",
      "ssl_id": "a27be832f2e9441c8127fe48e3b5ac67",
      "ssl_name": "cert_demo",
      "status": 3,
      "url_domain": "apigtest.example.com"
    }
  ],
  "size": 1,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:dict_name. Please refer to the support documentation"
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
