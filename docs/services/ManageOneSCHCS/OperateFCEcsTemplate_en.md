# OperateFCEcsTemplate

Perform operations on an Image, including converting an Image to an ECS, and converting an ECS to an Image.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcecs/templates/action`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --region
    required    string    header    Indicates an region ID.
  --X-Language
    optional    string    header    Indicates a language information.
  --cloud_infra_id
    required    string    body    Indicates the ID of the Cloud Resource Pool.
  --is_template
    required    boolean    body    Indicates the image operation type. Value false indicates an image is converted to an ECS. Value true indicates that an ECS is converted to an image.
  --template_id
    required    string    body    Indicates the image id.
```

## Examples

1. Run `hcloud ManageOneSCHCS OperateFCEcsTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS OperateFCEcsTemplate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "is_template": true,
    "template_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS OperateFCEcsTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "ac350cc7-523f-4119-8c97-b1e73fc98ee5"
}
```

## Common Error Codes

No built-in error code data for this service.
