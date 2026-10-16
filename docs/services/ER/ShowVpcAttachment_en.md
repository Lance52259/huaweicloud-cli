# ShowVpcAttachment

This API is used to query details about a VPC attachment.

- Service: ER (ER)
- API Version: v3
- Request: `GET /v3/{{project_id}}/enterprise-router/{{er_id}}/vpc-attachments/{{vpc_attachment_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --er_id
    required    string    path    Enterprise router ID
  --vpc_attachment_id
    required    string    path    VPC attachment ID
```

## Examples

```bash
hcloud ER ShowVpcAttachment --cli-profile=profileName --project_id=value --er_id=value --vpc_attachment_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "vpc_attachment": {
    "created_at": "2020-03-11T15:13:31Z",
    "id": "b70aee08-c671-4cad-9fd5-7381d163bcc8",
    "name": "vpc-attach",
    "project_id": "08d5a9564a704afda6039ae2babbef3c",
    "state": "available",
    "updated_at": "2020-03-11T15:13:31Z",
    "virsubnet_id": "0605767a9980d5762fbcc00b3537e757",
    "vpc_id": "b715e131-3371-4e17-a2de-4f669e24439a"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
