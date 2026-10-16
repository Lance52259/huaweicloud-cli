# RejectAttachment

Reject creating shared attachment

- Service: ER (ER)
- API Version: v3
- Request: `POST /v3/{{project_id}}/enterprise-router/{{er_id}}/attachments/{{attachment_id}}/reject`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --attachment_id
    required    string    path    Attachment ID
  --er_id
    required    string    path    Enterprise router ID
```

## Examples

```bash
hcloud ER RejectAttachment --cli-profile=profileName --project_id=value --attachment_id=value --er_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attachment": {
    "created_at": "2020-03-11T15:13:31Z",
    "description": "VPC attachment,",
    "id": "6f83b848-8331-4271-ac0c-ef94b7686402,",
    "name": "vpc attachment,",
    "project_id": "0605767a9980d5762fbcc00b3537e757",
    "resource_id": "b715e131-3371-4e17-a2de-4f669e24439a",
    "resource_project_id": "0605767a9980d5762fbcc00b3537e751",
    "resource_type": "VPC",
    "state": "avaliable",
    "tags": null,
    "updated_at": "2020-03-11T15:13:31Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
