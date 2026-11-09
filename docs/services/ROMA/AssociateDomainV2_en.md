# AssociateDomainV2

A user-defined domain name takes effect only after the CNAME is added to the subdomain name of the API group. For details, see section "Adding a Record Set of the CAME Type" in the Domain Name Service User Guide.
 An API group can be bound to a maximum of five domain names. After you bind a domain name to an API group, APIs in the group can be called using the domain name.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/api-groups/{{group_id}}/domains`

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
    required    string    path    Instance ID.
  --min_ssl_version
    optional    string    body    Minimum SSL version. TLS 1.1 and TLS 1.2 are supported.
  --url_domain
    optional    string    body    Custom domain name, which can contain a maximum of 255 characters and must comply with domain name specifications.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA AssociateDomainV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA AssociateDomainV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
hcloud ROMA AssociateDomainV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
{
  "id": "c5e0d5ba62a34d26ad5c709ae22c1a17",
  "min_ssl_version": "TLSv1.1",
  "status": 3,
  "url_domain": "www.company.com"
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
