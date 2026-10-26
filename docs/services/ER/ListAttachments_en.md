# ListAttachments

This API is used to query the attachments of the enterprise router.

- Service: ER (ER)
- API Version: v3
- Request: `GET /v3/{{project_id}}/enterprise-router/{{er_id}}/attachments`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --er_id
    required    string    path    Enterprise router ID
  --limit
    optional    integer    query    Number of records on each page.
    Value range: 0 to 2000
  --marker
    optional    string    query    ID of the last enterprise router on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with limit.
  --resource_id.[N]
    optional    array<string>    query    Attachment resource IDs
  --resource_type.[N]
    optional    array<string>    query    Attachment type:
    - **vpc**: VPC attachment
    - **vpn**: VPN gateway attachment
    - **vgw**: virtual gateway attachment
    - **peering**: peering connection attachment. A cloud connection is used to connect two enterprise routers from different regions.
  --sort_dir.[N]
    optional    array<string>    query    Sorting order, including **asc** (ascending order) and **desc** (descending order). The default value is **asc**.
  --sort_key.[N]
    optional    array<string>    query    Sort by ID, name, or state. By default, ID is used.
  --state.[N]
    optional    array<string>    query    Attachment status: **pending**, **available**, **modifying**, **deleting**, **deleted**, **failed**, **pending_acceptance**, **rejected**, and **initiating_request**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ER ListAttachments --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER ListAttachments --skeleton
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
    "limit": 1,
    "marker": "value",
    "resource_id.[N]": [
      "value1"
    ],
    "resource_type.[N]": [
      "value1"
    ],
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ],
    "state.[N]": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ER ListAttachments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attachments": [
    {
      "created_at": "2020-03-11T15:13:31Z",
      "description": "vpc attachment",
      "id": "6f83b848-8331-4271-ac0c-ef94b7686402",
      "name": "vpc-001",
      "project_id": "0605767a9980d5762fbcc00b3537e757",
      "resource_id": "b715e131-3371-4e17-a2de-4f669e24439a",
      "resource_type": "vpc",
      "state": "available",
      "updated_at": "2020-03-11T15:13:31Z"
    },
    {
      "created_at": "2020-03-11T15:13:31Z",
      "description": "for test",
      "id": "6f83b848-8331-4271-ac0c-ef94b7686403",
      "name": "vpc-002",
      "project_id": "0605767a9980d5762fbcc00b3537e757",
      "resource_id": "4b8567f6-358f-4a7f-8cd3-3cbb82c0b25f",
      "resource_type": "vpc",
      "state": "available",
      "updated_at": "2020-03-11T15:13:31Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "1"
  },
  "request_id": "b715e131-3371-4e17-a2de-4f669e24439a"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
