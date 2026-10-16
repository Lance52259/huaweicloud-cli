# ShowImageMember

This API is used to query details about a tenant with whom the image is shared.

- Service: IMS (IMS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/cloudimages/{{image_id}}/members/{{member_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_id
    required    string    path    Specifies the image ID.
  --member_id
    required    string    path    Specifies the member ID.
```

## Examples

```bash
hcloud IMS ShowImageMember --cli-profile=profileName --project_id=value --image_id=value --member_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Specifies the image sharing status.
  created_at
    string    Specifies the time when a shared image was created. The value is in UTC format.
  updated_at
    string    Specifies the time when a shared image was updated. The value is in UTC format.
  image_id
    string    Specifies the image ID.
  member_id
    string    Specifies the member ID.
  schema
    string    Specifies the sharing schema.
  member_type
    string    Specifies the member type
  urn
    string    Specifies the URN. The urn field is returned only when the type of member_type is organization.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2023-08-23T04:09:12Z",
  "image_id": "370befec-a369-475e-a224-44a45927a8fe",
  "member_id": "ou-qdjrky7i07higfa4f6reqv9etybmp4ng",
  "member_type": "organization",
  "schema": "/v2/schemas/member",
  "status": "accepted",
  "updated_at": "2023-08-23T04:09:12Z",
  "urn": "organizations::6c031a41eefc480bb60f20c003891fcd:ou:o-z5142zmm6p5cumsxralfljeb3qrwqamd/ou-qdjrky7i07higfa4f6reqv9etybmp4ng"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
