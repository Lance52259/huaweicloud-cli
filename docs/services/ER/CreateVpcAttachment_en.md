# CreateVpcAttachment

This API is used to create a VPC attachment for an enterprise router.

- Service: ER (ER)
- API Version: v3
- Request: `POST /v3/{{project_id}}/enterprise-router/{{er_id}}/vpc-attachments`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Client-Token
    optional    string    header    Idempotence identifier
  --er_id
    required    string    path    Enterprise router ID
  --vpc_attachment.name
    required    string    body    VPC attachment name. The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  --vpc_attachment.virsubnet_id
    required    string    body    VPC subnet ID. The value contains a maximum of 36 characters in UUID format with hyphens (-).
  --vpc_attachment.vpc_id
    required    string    body    VPC ID. The value contains a maximum of 36 characters in UUID format with hyphens (-).
  --vpc_attachment.auto_create_vpc_routes
    optional    boolean    body    The default value is false. If the value is set to true, a route with the enterprise router as the next hop will be automatically added to the route tables of the VPC.
  --vpc_attachment.description
    optional    string    body    Supplementary information. The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --vpc_attachment.tags.[N].key
    optional    string    body    Tag key. The value can contain a maximum of 36 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_).
  --vpc_attachment.tags.[N].value
    optional    string    body    Tag value. The value can contain a maximum of 43 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), underscores (_), periods (.).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ER CreateVpcAttachment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER CreateVpcAttachment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "vpc_attachment": {
      "auto_create_vpc_routes": true,
      "description": "",
      "name": "vpc att",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "virsubnet_id": "212d3f0b-8496-472d-bc99-05a7c96d6655",
      "vpc_id": "a43c55e9-4911-4030-90e6-5c2bf6ae6fe0"
    }
  },
  "path": {
    "er_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ER CreateVpcAttachment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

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

### Successful response example (HTTP 202)

```json
{
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "vpc_attachment": {
    "auto_create_vpc_routes": false,
    "created_at": "2020-03-11T15:13:31Z",
    "id": "6f83b848-8331-4271-ac0c-ef94b7686402",
    "name": "vpc-atta",
    "project_id": "08d5a9564a704afda6039ae2babbef3c",
    "state": "pending",
    "updated_at": "2020-03-11T15:13:31Z",
    "virsubnet_id": "0605767a9980d5762fbcc00b3537e757",
    "vpc_id": "b715e131-3371-4e17-a2de-4f669e24439a"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
