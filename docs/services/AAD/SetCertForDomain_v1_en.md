# SetCertForDomain

Creating Or Updating Certificate For Domain

- Service: AAD (AAD)
- API Version: v1
- Request: `POST /v1/{{project_id}}/aad/external/domains/certificate`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cert_name
    required    string    body    cert name
  --domain_id
    required    string    body    domain id
  --op_type
    required    integer    body    option type. 0 - upload, 1 - update
  --cert_file
    optional    string    body    cert file
  --cert_key_file
    optional    string    body    cert key file
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AAD SetCertForDomain/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AAD SetCertForDomain/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cert_file": "string",
    "cert_key_file": "string",
    "cert_name": "cert",
    "domain_id": "81c8xxxxxxxxxxxxxxxx11c9",
    "op_type": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AAD SetCertForDomain/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
