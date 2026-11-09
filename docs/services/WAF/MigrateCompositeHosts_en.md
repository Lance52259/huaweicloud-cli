# MigrateCompositeHosts

This API is only used for the professional and dedicated editions to support migrating domain names from one enterprise project to another.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/composite-waf/hosts/migration`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    required    string    query    Current enterprise project ID.
  --target_enterprise_project_id
    required    string    query    ID of the destination enterprise project.
  --host_ids.[N]
    required    array<string>    body    List of host IDs (**host_id**).
  --policy_id
    required    string    body    ID of the policy in the target enterprise project.
  --certificate_id
    optional    string    body    ID of the certificate in the target enterprise project.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF MigrateCompositeHosts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF MigrateCompositeHosts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "certificate_id": "string",
    "host_ids": [
      {}
    ],
    "policy_id": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "target_enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF MigrateCompositeHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  host_ids.[N]
    array<string>    List of host IDs (**host_id**).
  policy_id
    string    ID of the policy in the target enterprise project.
  certificate_id
    string    ID of the certificate in the target enterprise project.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "host_ids": [
    "6cc26af071de46479840b41c143bb79b"
  ],
  "policy_id": "b97ce5d4e38d4eaf94d65be7372974a8"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
