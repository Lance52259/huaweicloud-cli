# CreateInstanceNamespace

Create Namespace

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/namespaces`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
  --metadata.public
    required    string    body    Whether the namespace is public. Possible values: 'true', 'false'
  --namespace_name
    required    string    body    Namespace name. Must start and end with lowercase letters or digits. Can contain lowercase letters, digits, periods, underscores, or hyphens (periods, underscores, and hyphens cannot be consecutive). Length: 1-64 characters.
  --metadata.auto_scan
    optional    string    body    Whether artifact scans are automatically triggered when artifacts are uploaded. The value can be true or false.
  --metadata.prevent_vul
    optional    string    body    Whether to enable artifact blocking. The value can be true or false.
  --metadata.severity
    optional    string    body    If blocking is enabled and there is a vulnerability whose severity is higher than the value of this parameter, the image cannot be pulled. The value can be none, low, medium, high, or critical.
  --tags.[N].key
    optional    string    body    Tag key, up to 128 Unicode characters.
  --tags.[N].value
    optional    string    body    Tag value, up to 255 Unicode characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR CreateInstanceNamespace --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR CreateInstanceNamespace --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "metadata": {
      "auto_scan": "true",
      "prevent_vul": "true",
      "public": "true",
      "severity": "none"
    },
    "namespace_name": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR CreateInstanceNamespace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  id
    integer    Namespace ID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "id": 1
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
