# AttachEip

This API is used to bind or unbind an EIP.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/public-ip`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --is_bind
    required    boolean    body    - **true**: Bind an EIP.
     - **false**: Unbind an EIP.
  --public_ip
    optional    string    body    EIP to be bound. The value must be in the standard IP address format. When **is_bind** is **true**, this parameter is mandatory.
  --public_ip_id
    optional    string    body    EIP ID. The value must be in the standard UUID format. When **is_bind** is **true**, this parameter is mandatory.
```

## Examples

1. Run `hcloud RDS AttachEip --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS AttachEip --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "is_bind": true,
    "public_ip": "value",
    "public_ip_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS AttachEip --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP default)

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
