# ListVpcAttachments

This API is used to query the VPC attachments of the enterprise router.

- Service: ER (ER)
- API Version: v3
- Request: `GET /v3/{{project_id}}/enterprise-router/{{er_id}}/vpc-attachments`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --er_id
    required    string    path    Enterprise router ID
  --id
    optional    array    query    Query by resource ID. Multiple resources can be queried at a time.
  --limit
    optional    integer    query    Number of records on each page.
    Value range: 0 to 2000
  --marker
    optional    string    query    ID of the last enterprise router on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with limit.
  --sort_dir
    optional    array    query    Sorting order, including **asc** (ascending order) and **desc** (descending order). The default value is **asc**.
  --sort_key
    optional    array    query    Sort by ID, name, or state. By default, ID is used.
  --state
    optional    array    query    Attachment status: **pending**, **available**, **modifying**, **deleting**, **deleted**, **failed**, **pending_acceptance**, **rejected**, and **initiating_request**
  --vpc_id
    optional    array    query    VPC id
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ER ListVpcAttachments --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER ListVpcAttachments --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "er_id": "value",
    "project_id": "value"
  },
  "query": {
    "id": [
      "value1"
    ],
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "value1"
    ],
    "state": [
      "value1"
    ],
    "vpc_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ER ListVpcAttachments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  vpc_attachments.[N].id
    string    VPC attachment ID
  vpc_attachments.[N].name
    string    VPC attachment name
  vpc_attachments.[N].vpc_id
    string    VPC id
  vpc_attachments.[N].virsubnet_id
    string    VPC subnet ID
  vpc_attachments.[N].auto_create_vpc_routes
    boolean    The default value is false. If this parameter is set to true, routes with this enterprise router as the next hop and 10.0.0.0/8, 172.16.0.0/12, and 192.168.0.0/16 as the destinations will be automatically added to the route tables of the VPC.
  vpc_attachments.[N].state
    string    VPC attachment status: **pending**, **available**, **modifying**, **deleting**, **deleted**, **failed**, **initiating_request**, **rejected**, and **pending_acceptance**
  vpc_attachments.[N].created_at
    string    Creation time
  vpc_attachments.[N].updated_at
    string    Update time
  vpc_attachments.[N].tags.[N].key
    string    Tag key. The value can contain a maximum of 36 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_).
  vpc_attachments.[N].tags.[N].value
    string    Tag value. The value can contain a maximum of 43 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), underscores (_), periods (.).
  vpc_attachments.[N].description
    string    Supplementary information about the VPC attachment
  vpc_attachments.[N].project_id
    string    Project ID
  vpc_attachments.[N].vpc_project_id
    string    ID of the project that the VPC belongs to
  page_info.next_marker
    string    Marker of the next page. If the value is empty, the resource is on the last page.
  page_info.current_count
    integer    Number of resources in the list
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "1"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "vpc_attachments": [
    {
      "created_at": "2020-03-11T15:13:31Z",
      "id": "6f83b848-8331-4271-ac0c-ef94b7686402",
      "name": "vpc-attach-01",
      "project_id": "08d5a9564a704afda6039ae2babbef3c",
      "state": "available",
      "updated_at": "2020-03-11T15:13:31Z",
      "virsubnet_id": "0605767a9980d5762fbcc00b3537e757",
      "vpc_id": "b715e131-3371-4e17-a2de-4f669e24439a"
    },
    {
      "created_at": "2020-03-11T15:13:31Z",
      "id": "6f83b848-8331-4271-ac0c-ef94b7686402",
      "name": "vpc-attach-01",
      "project_id": "08d5a9564a704afda6039ae2babbef3c",
      "state": "available",
      "updated_at": "2020-03-11T15:13:31Z",
      "virsubnet_id": "2b55f334-a15e-43a9-ab11-b34c2dbb6fac",
      "vpc_id": "4b8567f6-358f-4a7f-8cd3-3cbb82c0b25f"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
