# ShowVpcAttachment

This API is used to query details about a VPC attachment.

- Service: ER (ER)
- API Version: v3
- Request: `GET /v3/{{project_id}}/enterprise-router/{{er_id}}/vpc-attachments/{{vpc_attachment_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output

Successful response (HTTP 200) fields:

```text
  vpc_attachment.id
    string    VPC attachment ID
  vpc_attachment.name
    string    VPC attachment name
  vpc_attachment.vpc_id
    string    VPC id
  vpc_attachment.virsubnet_id
    string    VPC subnet ID
  vpc_attachment.auto_create_vpc_routes
    boolean    The default value is false. If this parameter is set to true, routes with this enterprise router as the next hop and 10.0.0.0/8, 172.16.0.0/12, and 192.168.0.0/16 as the destinations will be automatically added to the route tables of the VPC.
  vpc_attachment.state
    string    VPC attachment status: **pending**, **available**, **modifying**, **deleting**, **deleted**, **failed**, **initiating_request**, **rejected**, and **pending_acceptance**
  vpc_attachment.created_at
    string    Creation time
  vpc_attachment.updated_at
    string    Update time
  vpc_attachment.tags.[N].key
    string    Tag key. The value can contain a maximum of 36 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_).
  vpc_attachment.tags.[N].value
    string    Tag value. The value can contain a maximum of 43 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), underscores (_), periods (.).
  vpc_attachment.description
    string    Supplementary information about the VPC attachment
  vpc_attachment.project_id
    string    Project ID
  vpc_attachment.vpc_project_id
    string    ID of the project that the VPC belongs to
  request_id
    string    Request ID
```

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
