# CreateDomain

This API is used to create a protected domain name.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `POST /v1/edgesec/configuration/domains`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_name
    required    string    body    Protected domain name (port allowed).
  --enterprise_project_id
    required    string    body    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS). The default value is 0.
  --description
    optional    string    body    Domain name description.
  --policy_id
    optional    string    body    ID of the policy associated with the protected domain name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EdgeSec CreateDomain --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec CreateDomain --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "test",
    "domain_name": "xxx.test.com",
    "enterprise_project_id": "0",
    "policy_id": "349ddaea671b4a44b9d4ca37c26f7e62"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EdgeSec CreateDomain --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
