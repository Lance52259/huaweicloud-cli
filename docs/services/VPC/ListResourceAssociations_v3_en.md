# ListResourceAssociations

This API is used to query resource associations, including the types, IDs, and project IDs of resources and instances. Resources such as network interfaces can be associated with instances of advanced services, such as ELB.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/vpc/resource-associations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    optional    array<string>    query    **Definition**
    Instance ID, which is used for filtering. Multiple IDs can be specified for filtering.
    **Range**
    Load balancer ID.
  --instance_project_id
    optional    string    query    **Definition**
    Project ID of the instance. If this parameter is specified, the query is performed based on the project ID.
    **Range**
    N/A
  --instance_type
    optional    array<string>    query    **Definition**
    Instance type. If this parameter is specified, the query is performed based on the instance type. Multiple instance types can be specified for filtering.
    **Range**
    - **ELB**: load balancer
  --limit
    optional    integer    query    **Definition**:
    Number of records displayed on each page.
    **Range**:
    0 to 2000
  --marker
    optional    string    query    **Definition**:
    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
    **Range**:
    The value is in UUID format with hyphens (-).
  --resource_id
    optional    array<string>    query    **Definition**
    Resource ID. If this parameter is specified, resources are filtered by ID. Multiple IDs can be specified for filtering.
    **Range**
    The value can be the ID of an elastic network interface or supplementary network interface.
  --resource_project_id
    optional    string    query    **Definition**
    The ID of the project to which the resource belongs. If this parameter is specified, resources are filtered by project ID.
    **Range**
    N/A
  --resource_type
    optional    array<string>    query    **Definition**
    Resource type. If this parameter is specified, resources are filtered by resource type. Multiple resource types can be specified.
    **Range**
    - **port**: elastic network interface
    - **subeni**: supplementary network interface
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListResourceAssociations/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListResourceAssociations/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "instance_id": [
      "value1"
    ],
    "instance_project_id": "value",
    "instance_type": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "resource_id": [
      "value1"
    ],
    "resource_project_id": "value",
    "resource_type": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListResourceAssociations/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    **Definition**
    Request ID.
    **Range**
    N/A
  resource_associations.[N].id
    string    **Definition**
    ID of the association between a resource and an instance.
    **Range**
    N/A
  resource_associations.[N].resource_id
    string    **Definition**
    Resource ID.
    **Range**
    N/A
  resource_associations.[N].resource_type
    string    **Definition**
    Resource type.
    **Range**
    - **port**: elastic network interface
    - **subeni**: supplementary network interface
  resource_associations.[N].resource_project_id
    string    **Definition**
    ID of the project to which the resource belongs.
    **Range**
    N/A
  resource_associations.[N].instance_id
    string    **Definition**
    Instance ID.
    **Range**
    N/A
  resource_associations.[N].instance_type
    string    **Definition**
    Instance type.
    **Range**
    - **ELB**: load balancer
  resource_associations.[N].instance_project_id
    string    **Definition**
    Project ID.
    **Range**
    N/A
  page_info.previous_marker
    string    First record on the current page
  page_info.current_count
    integer    Total number of records on the current page
  page_info.next_marker
    string    Last record on the current page. This parameter does not exist if the page is the last one.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 2,
    "previous_marker": "4aa73aa9-9402-461a-8cf0-31c8e6b612d1"
  },
  "request_id": "7bf6704ac786da56fc1c517b5abd19b2",
  "resource_associations": [
    {
      "id": "4aa73aa9-9402-461a-8cf0-31c8e6b612d1",
      "instance_id": "80489e14-30c2-4c60-a486-bdc1809740e5",
      "instance_project_id": "5e122060ce2840e39c765feb7e6d5b6b",
      "instance_type": "ELB",
      "resource_id": "c5fcc0cd-d025-41d6-8021-43d155e01031",
      "resource_project_id": "5e122060ce2840e39c765feb7e6d5b6b",
      "resource_type": "subeni"
    },
    {
      "id": "23775f49-927b-44b9-acba-5ddd1a53c187",
      "instance_id": "73980090-c383-4510-bfa2-433149a5b298",
      "instance_project_id": "5e122060ce2840e39c765feb7e6d5b6b",
      "instance_type": "ELB",
      "resource_id": "c5fcc0cd-d025-41d6-8021-43d155e01031",
      "resource_project_id": "5e122060ce2840e39c765feb7e6d5b6b",
      "resource_type": "subeni"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
