# UpdateInstanceNamespace

Update Namespace

- Service: SWR (SWR)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
  --namespace_name
    required    string    path    Namespace name, must start with a lowercase letter or digit, followed by lowercase letters, digits, dots, underscores, or hyphens (dots, underscores, and hyphens cannot be consecutive), and end with a lowercase letter or digit, 1-64 characters.
  --metadata.public
    required    string    body    Whether the namespace is public. Possible values: 'true', 'false'
  --cve_allowlist.expires_at
    optional    integer    body    Validity period of the CVE allowlist. The value is the number of seconds since January 1, 1970. If no validity period is configured, the allowlist never expires.
  --cve_allowlist.id
    optional    integer    body    Allowlist ID. The allowlist ID is returned when the namespace information is queried.
  --cve_allowlist.items.[N].cve_id
    optional    string    body    CVE ID, for example, CVE-2019-10164.
  --cve_allowlist.namespace_id
    optional    integer    body    Namespace ID of the CVE allowlist.
  --metadata.auto_scan
    optional    string    body    Whether artifact scans are automatically triggered when artifacts are uploaded. The value can be true or false.
  --metadata.prevent_vul
    optional    string    body    Whether to enable artifact blocking. The value can be true or false.
  --metadata.severity
    optional    string    body    If blocking is enabled and there is a vulnerability whose severity is higher than the value of this parameter, the image cannot be pulled. The value can be none, low, medium, high, or critical.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR UpdateInstanceNamespace --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR UpdateInstanceNamespace --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cve_allowlist": {
      "expires_at": 1,
      "id": 1,
      "items": [
        {
          "cve_id": "value"
        }
      ],
      "namespace_id": 1
    },
    "metadata": {
      "auto_scan": "value",
      "prevent_vul": "value",
      "public": "value",
      "severity": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR UpdateInstanceNamespace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  namespace_name
    string    Namespace name
  metadata.public
    string    Whether the namespace is public. Possible values: 'true', 'false'
  metadata.auto_scan
    string    Whether artifact scans are automatically triggered when artifacts are uploaded. The value can be true or false.
  metadata.prevent_vul
    string    Whether to enable artifact blocking. The value can be true or false.
  metadata.severity
    string    If blocking is enabled and there is a vulnerability whose severity is higher than the value of this parameter, the image cannot be pulled. The value can be none, low, medium, high, or critical.
  cve_allowlist.id
    integer    Allowlist ID. The allowlist ID is returned when the namespace information is queried.
  cve_allowlist.namespace_id
    integer    Namespace ID of the CVE allowlist.
  cve_allowlist.expires_at
    integer    Validity period of the CVE allowlist. The value is the number of seconds since January 1, 1970. If no validity period is configured, the allowlist never expires.
  cve_allowlist.items.[N].cve_id
    string    CVE ID, for example, CVE-2019-10164.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metadata": {
    "public": "true"
  },
  "namespace_name": "library"
}
```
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
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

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
