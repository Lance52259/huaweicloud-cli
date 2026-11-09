# UpdateAttachment

This API is used to update basic information about an attachment.

- Service: ER (ER)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/enterprise-router/{{er_id}}/attachments/{{attachment_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --attachment_id
    required    string    path    Attachment ID
  --er_id
    required    string    path    Enterprise router ID
  --attachment.description
    optional    string    body    Supplementary information about the attachment. The value contains a maximum of 36 characters in UUID format with hyphens (-).
  --attachment.name
    optional    string    body    Attachment name. The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ER UpdateAttachment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER UpdateAttachment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "attachment": {
      "description": "string",
      "name": "string"
    }
  },
  "path": {
    "attachment_id": "value",
    "er_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ER UpdateAttachment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  attachment.name
    string    Attachment name
  attachment.id
    string    Attachment ID
  attachment.description
    string    Supplementary information
  attachment.state
    string    Attachment status: **pending**, **available**, **modifying**, **deleting**, **deleted**, **failed**, **pending_acceptance**, **rejected**, and **initiating_request**
  attachment.created_at
    string    Creation time
  attachment.updated_at
    string    Update time
  attachment.tags.[N].key
    string    Tag key. The value can contain a maximum of 36 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_).
  attachment.tags.[N].value
    string    Tag value. The value can contain a maximum of 43 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), underscores (_), periods (.).
  attachment.project_id
    string    Project ID
  attachment.resource_id
    string    Attached resource ID on its own service console
  attachment.resource_type
    string    The following types of attachments are available:
    - **vgw**: Virtual gateway attachment
    - **vpn**: VPN gateway attachment
    - **peering**: peering connection attachment. A cloud connection is used to connect enterprise routers from different regions.
    - **connect**: connect attachment
  attachment.resource_project_id
    string    ID of the project that the resource belongs to
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attachment": {
    "created_at": "2020-03-11T15:13:31Z",
    "description": "attachment",
    "id": "b70aee08-c671-4cad-9fd5-7381d163bcc8",
    "name": "attachment",
    "project_id": "08d5a9564a704afda6039ae2babbef3c",
    "resource_id": "b715e131-3371-4e17-a2de-4f669e24439a",
    "resource_project_id": "0605767a9980d5762fbcc00b3537e757",
    "resource_type": "vpc",
    "state": "avaliable",
    "updated_at": "2020-03-11T15:13:31Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
