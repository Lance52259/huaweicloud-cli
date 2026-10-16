# GlanceShowImageMember

This API is used to query details about a tenant with whom the image is shared.

- Service: IMS (IMS)
- API Version: v2
- Request: `GET /v2/images/{{image_id}}/members/{{member_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --image_id
    required    string    path    Specifies the image ID.
  --member_id
    required    string    path    Specifies the member ID.
```

## Examples

```bash
hcloud IMS GlanceShowImageMember --cli-profile=profileName --image_id=value --member_id=value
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
    string    Specifies the member type.
  urn
    string    Specifies the organization URN.This field is returned only when member_type is set to organization.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2016-09-01T02:05:14Z",
  "image_id": "d164b5df-1bc3-4c3f-893e-3e471fd16e64",
  "member_id": "edc89b490d7d4392898e19b2deb34797",
  "schema": "/v2/schemas/member",
  "status": "accepted",
  "updated_at": "2016-09-01T02:37:11Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
