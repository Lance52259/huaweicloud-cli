# GlanceUpdateImageMember

This API is used to update the image sharing status when a tenant accepts or rejects a shared image.

- Service: IMS (IMS)
- API Version: v2
- Request: `PUT /v2/images/{{image_id}}/members/{{member_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --image_id
    required    string    path    Specifies the image ID.
  --member_id
    required    string    path    Specifies the member ID.
  --status
    required    string    body    Specifies whether a shared image will be accepted or declined.
    Available values include:
    accepted: indicates that a shared image is accepted. After an image is accepted, the image is displayed in the image list. You can use the image to create ECSs.
    rejected: indicates that a shared image is declined. After an image is rejected, the image is not displayed in the image list. However, you can still use the image to create ECSs.
  --vault_id
    optional    string    body    Specifies the ID of a vault.
    This parameter is mandatory if you want to accept a shared full-ECS image created from a CBR backup.
    You can obtain the vault ID from the CBR console or Querying the Vault List.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IMS GlanceUpdateImageMember --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IMS GlanceUpdateImageMember --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "status": "accepted",
    "vault_id": "string"
  },
  "path": {
    "image_id": "value",
    "member_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IMS GlanceUpdateImageMember --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
