# ShowResourceBindEnterpriseProject

This API is used to query details about resources added to an enterprise project.

- Service: EPS (EPS)
- API Version: v1
- Request: `POST /v1.0/enterprise-projects/{{enterprise_project_id}}/resources/filter`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --enterprise_project_id
    required    string    path    Enterprise project ID.
  --resource_types.[N]
    required    array<string>    body    Resource type list. The value of this parameter is case-sensitive. Example: ecs, scaling_group, images, disk, vpcs, security-groups, shared_bandwidth,
    eip, cdn, etc.
  --limit
    optional    integer    body    Number of records to be queried. If this parameter is not passed, the default value 1000 is used. The maximum value is 1000 and the minimum value is 1.
  --matches.[N].key
    optional    string    body    Key. If the matches parameter exists, this parameter is mandatory and is fixed at resource_name.
  --matches.[N].value
    optional    string    body    Value. The value is the resource name. If the matches parameter is available, this parameter is mandatory and fuzzy search is used by default, for example, message.com. Enter a maximum of 255 characters.
  --offset
    optional    integer    body    Index position. The query starts from the next data record specified by offset. The value must be a number and cannot be a negative number. The default value is 0.
  --projects.[N]
    optional    array<string>    body    Project ID list. This parameter is mandatory when resource_types is set to a region-level resource.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EPS ShowResourceBindEnterpriseProject --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EPS ShowResourceBindEnterpriseProject --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "limit": 0,
    "matches": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "offset": 0,
    "projects": [
      {}
    ],
    "resource_types": [
      {}
    ]
  },
  "path": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EPS ShowResourceBindEnterpriseProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].enterprise_project_id
    string    Enterprise project ID.
  resources.[N].project_id
    string    ProjectID
  resources.[N].project_name
    string    Project name.
  resources.[N].resource_detail
    object    Resource details.
  resources.[N].resource_id
    string    Resource ID.
  resources.[N].resource_name
    string    Resource name.
  resources.[N].resource_type
    string    Resource type.
  errors.[N].error_code
    string    Error code.
  errors.[N].error_msg
    string    Error description.
  errors.[N].project_id
    string    ProjectID
  errors.[N].resource_type
    string    Resource type.
  total_count
    integer    Total number of resources in an enterprise project.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errors": [],
  "resources": [
    {
      "enterprise_project_id": "0",
      "project_id": "e1eb7c40cbea4c8389cde527594a306d",
      "project_name": "XXXX",
      "resource_detail": null,
      "resource_id": "b621f5ae-b5c1-49d7-a660-752c445434b4",
      "resource_name": "lhj1-volume-0001",
      "resource_type": "disk"
    },
    {
      "enterprise_project_id": "0",
      "project_id": "e1eb7c40cbea4c8389cde527594a306d",
      "project_name": "XXXX",
      "resource_detail": null,
      "resource_id": "87c9edc9-f66c-48b8-a22f-372b2e22d579",
      "resource_name": "lhj2-volume-0002",
      "resource_type": "disk"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
