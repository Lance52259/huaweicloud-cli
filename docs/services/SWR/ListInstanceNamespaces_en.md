# ListInstanceNamespaces

List Namespaces

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
  --limit
    optional    integer    query    Number of items to return, default is 10, maximum is 100. **Note: The offset and limit parameters must be used together, and offset must be 0 or a multiple of limit.**
  --name
    optional    string    query    Namespace name, must start with a lowercase letter or digit, followed by lowercase letters, digits, dots, underscores, or hyphens (dots, underscores, and hyphens cannot be consecutive), and end with a lowercase letter or digit, 1-64 characters.
  --offset
    optional    integer    query    Starting index, default value is 0. **Note: The offset and limit parameters must be used together, and offset must be 0 or a multiple of limit.**
  --order_column
    optional    string    query    Sort by column, can be set to updated_at (sort by update time)
  --order_type
    optional    string    query    Sort type, can be set to desc (descending) or asc (ascending), used with order_column
  --public
    optional    string    query    Whether public, defaults to false if not provided or not true
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListInstanceNamespaces --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstanceNamespaces --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_column": "value",
    "order_type": "value",
    "public": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListInstanceNamespaces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  namespaces.[N].name
    string    Namespace name
  namespaces.[N].metadata.public
    string    Whether the namespace is public. Possible values: 'true', 'false'
  namespaces.[N].metadata.auto_scan
    string    Whether artifact scans are automatically triggered when artifacts are uploaded. The value can be true or false.
  namespaces.[N].metadata.prevent_vul
    string    Whether to enable artifact blocking. The value can be true or false.
  namespaces.[N].metadata.severity
    string    If blocking is enabled and there is a vulnerability whose severity is higher than the value of this parameter, the image cannot be pulled. The value can be none, low, medium, high, or critical.
  namespaces.[N].namespace_id
    integer    Namespace ID
  namespaces.[N].created_at
    string    Creation time
  namespaces.[N].updated_at
    string    Update time
  namespaces.[N].repo_count
    integer    Number of images
  namespaces.[N].cve_allowlist.id
    integer    Allowlist ID.
  namespaces.[N].cve_allowlist.namespace_id
    integer    Namespace ID of the CVE allowlist.
  namespaces.[N].cve_allowlist.expires_at
    integer    Validity period of the CVE allowlist. If no validity period is configured, the allowlist never expires.
  namespaces.[N].cve_allowlist.items.[N].cve_id
    string    CVE ID, for example, CVE-2019-10164.
  namespaces.[N].cve_allowlist.creation_time
    string    Time when the CVE allowlist was created.
  namespaces.[N].cve_allowlist.update_time
    string    Time when the CVE allowlist was updated.
  namespaces.[N].tags.[N].key
    string    Tag key, up to 128 Unicode characters.
  namespaces.[N].tags.[N].value
    string    Tag value, up to 255 Unicode characters.
  total
    integer    Total number of namespaces
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "namespaces": [
    {
      "created_at": "2021-02-19T08:23:28.519Z",
      "metadata": {
        "public": "false"
      },
      "name": "testabc",
      "namespace_id": 142,
      "repo_count": 0,
      "updated_at": "2021-02-19T08:23:28.519Z"
    }
  ],
  "total": 18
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
