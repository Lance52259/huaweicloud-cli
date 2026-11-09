# AcceptAttachment

Accept creating shared attachment

- Service: ER (ER)
- API Version: v3
- Request: `POST /v3/{{project_id}}/enterprise-router/{{er_id}}/attachments/{{attachment_id}}/accept`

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
```

## Examples

```bash
hcloud ER AcceptAttachment --cli-profile=profileName --project_id=value --attachment_id=value --er_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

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

### Successful response example (HTTP 202)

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
