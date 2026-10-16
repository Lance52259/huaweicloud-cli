# ResizeFlavor

This API is used to change the node class of a DDM instance.

- Service: DDM (DDM)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/flavor`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --spec_code
    required    string    body    Resource specification code of the new node class.
  --group_id
    optional    string    body    This parameter is not required if the instance has only one node group. Each instance has one node group by default. If you need to create multiple node groups, set this parameter to the ID of the group whose node class you want to change.
  --is_auto_pay
    optional    boolean    body    Whether the order is automatically paid when you change the node class of a yearly/monthly instance. This parameter does not affect the billing mode of automatic renewal. The value can be: true, indicating that the order will be automatically paid from your account. false (default value), indicating that the order needs to be manually paid from your account.
```

## Examples

1. Run `hcloud DDM ResizeFlavor --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ResizeFlavor --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "group_id": "value",
    "is_auto_pay": true,
    "spec_code": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM ResizeFlavor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "2x414788a5112333a02390e2eb0ea227"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Invalid parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
