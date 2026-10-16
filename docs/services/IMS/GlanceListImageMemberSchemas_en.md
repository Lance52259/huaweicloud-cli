# GlanceListImageMemberSchemas

This API is used to query an image member list schema, which allows you to view image member attributes and their data types.

- Service: IMS (IMS)
- API Version: v2
- Request: `GET /v2/schemas/members`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud IMS GlanceListImageMemberSchemas --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  links.[N].href
    string    Specifies the domain name.
  links.[N].rel
    string    Specifies the domain name description.
  name
    string    Specifies the schema name.
  properties
    object    Describes basic image attributes, including the type and usage of each attribute.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": [
    {
      "href": "{schema}",
      "rel": "describedby"
    }
  ],
  "name": "members",
  "properties": {
    "members": {
      "items": {
        "name": "member",
        "properties": {
          "created_at": {
            "description": "Date and time of image member creation",
            "type": "string"
          },
          "image_id": {
            "description": "An identifier for the image",
            "pattern": "^([0-9a-fA-F]){8}-([0-9a-fA-F]){4}-([0-9a-fA-F]){4}-([0-9a-fA-F]){4}-([0-9a-fA-F]){12}$",
            "type": "string"
          },
          "member_id": {
            "description": "An identifier for the image member (tenantId)",
            "type": "string"
          },
          "schema": {
            "readOnly": true,
            "type": "string"
          },
          "status": {
            "description": "The status of this image member",
            "enum": [
              "pending",
              "accepted",
              "rejected"
            ],
            "type": "string"
          },
          "updated_at": {
            "description": "Date and time of last modification of image member",
            "type": "string"
          }
        }
      },
      "type": "array"
    },
    "schema": {
      "type": "string"
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
