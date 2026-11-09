# UpdateDomainV2

This API is used to modify the configuration of a domain name bound to an API group.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apic/instances/{{instance_id}}/api-groups/{{group_id}}/domains/{{domain_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_id
    required    string    path    Domain ID.
  --group_id
    required    string    path    API group ID.
  --instance_id
    required    string    path    Instance ID.
  --min_ssl_version
    optional    string    body    Minimum SSL version. TLS 1.1 and TLS 1.2 are supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA UpdateDomainV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA UpdateDomainV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "min_ssl_version": "TLSv1.1"
  },
  "path": {
    "domain_id": "value",
    "group_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA UpdateDomainV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Domain ID.
  min_ssl_version
    string    Minimum SSL version supported.
  status
    integer    CNAME resolution status.
     - 1: not parsed
     - 2: parsing
     - 3: parsing succeeded
     - 4: parsing failed
  url_domain
    string    Custom domain name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "0a515af69f4e4dcca84fbf85f68c0e27",
  "min_ssl_version": "TLSv1.2",
  "status": 3,
  "url_domain": "www.example.com"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.3474",
  "error_msg": "The API group ID in the URL does not match the API group to which the URL domain has been bound"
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
  "error_code": "APIG.3020",
  "error_msg": "The URL domain does not exist"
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
