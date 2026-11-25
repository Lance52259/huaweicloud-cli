# ShowInstanceNamespace

Retrieve Namespace Details

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}`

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
```

## Examples

```bash
hcloud SWR ShowInstanceNamespace --cli-profile=profileName --project_id=value --instance_id=value --namespace_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Namespace name
  metadata.public
    string    Whether the namespace is public. Possible values: 'true', 'false'
  metadata.auto_scan
    string    Whether artifact scans are automatically triggered when artifacts are uploaded. The value can be true or false.
  metadata.prevent_vul
    string    Whether to enable artifact blocking. The value can be true or false.
  metadata.severity
    string    If blocking is enabled and there is a vulnerability whose severity is higher than the value of this parameter, the image cannot be pulled. The value can be none, low, medium, high, or critical.
  namespace_id
    integer    Namespace ID
  created_at
    string    Creation time
  updated_at
    string    Update time
  repo_count
    integer    Number of images
  cve_allowlist.id
    integer    Allowlist ID.
  cve_allowlist.namespace_id
    integer    Namespace ID of the CVE allowlist.
  cve_allowlist.expires_at
    integer    Validity period of the CVE allowlist. If no validity period is configured, the allowlist never expires.
  cve_allowlist.items.[N].cve_id
    string    CVE ID, for example, CVE-2019-10164.
  cve_allowlist.creation_time
    string    Time when the CVE allowlist was created.
  cve_allowlist.update_time
    string    Time when the CVE allowlist was updated.
  tags.[N].key
    string    Tag key, up to 128 Unicode characters.
  tags.[N].value
    string    Tag value, up to 255 Unicode characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2020-11-19T02:58:54.809Z",
  "metadata": {
    "public": "true"
  },
  "name": "library",
  "namespace_id": 1,
  "repo_count": 12,
  "updated_at": "2020-11-19T02:58:54.809Z"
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
