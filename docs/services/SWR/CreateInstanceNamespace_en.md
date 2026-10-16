# CreateInstanceNamespace

Create Namespace

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/namespaces`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

1. Run `hcloud SWR CreateInstanceNamespace --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR CreateInstanceNamespace --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "metadata": {
      "auto_scan": "value",
      "prevent_vul": "value",
      "public": "value",
      "severity": "value"
    },
    "namespace_name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud SWR CreateInstanceNamespace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
