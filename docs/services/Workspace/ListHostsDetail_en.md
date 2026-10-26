# ListHostsDetail

Lists Workspace hosts.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/hosts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    optional    string    query    Workspace host region.
  --changes_since
    optional    string    query    Filters dedicated hosts whose status changes after a specified time.
    The date and timestamp format is ISO 8601: CCYY-MM-DDThh:mm:ss±hh:mm.
    If the **hh:mm** value is included, the time zone is returned as the UTC offset, for example, **2015-08-27T09:49:58-05:00**. If you omit the time zone, the UTC time zone is assumed.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --host_id
    optional    string    query    Workspace host ID.
  --host_type
    optional    string    query    Type.
  --host_type_name
    optional    string    query    Name of the Workspace host type.
  --limit
    optional    integer    query    Number of records displayed on each page.
  --marker
    optional    string    query    ID of the last record on the previous page. This parameter does not take effect when it is used together with **offset**.
  --name
    optional    string    query    Workspace host name.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --sort_field
    optional    string    query    Sorting field, which must be used together with **sort_type**.
    - **instance_total**: total number of instances on Workspace computers.
    - **available_vcpus**: number of available vCPU cores on Workspace computers.
    - **available_memory**: available memory size on Workspace computers.
  --sort_type
    optional    string    query    Sorting type, which defaults to ascending order. This parameter must be used together with **sort_field**.
    - **ASC**: ascending order.
    - **DESC**: descending order.
  --state
    optional    string    query    Workspace host status. The value can be **available**, **fault**, or **released**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListHostsDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListHostsDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "changes_since": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_type": "value",
    "host_type_name": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value",
    "state": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListHostsDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  dedicated_hosts.[N].dedicated_host_id
    string    Workspace host ID.
  dedicated_hosts.[N].name
    string    Workspace host name.
  dedicated_hosts.[N].auto_placement
    string    Whether to allow a cloud server to be automatically assigned to any available Workspace host when the server is created without a dedicated host ID specified. The value can be **on** or **off**.
  dedicated_hosts.[N].availability_zone
    string    Workspace host region.
  dedicated_hosts.[N].host_properties.vcpus
    integer    Number of vCPUs of the Workspace host.
  dedicated_hosts.[N].host_properties.cores
    integer    Number of physical cores on the Workspace host.
  dedicated_hosts.[N].host_properties.sockets
    integer    Number of physical sockets on the Workspace host.
  dedicated_hosts.[N].host_properties.memory
    integer    Physical memory size of the Workspace host.
  dedicated_hosts.[N].host_properties.host_type
    string    Workspace host type.
  dedicated_hosts.[N].host_properties.host_type_name
    string    Name of the Workspace host type.
  dedicated_hosts.[N].host_properties.available_instance_capacities.[N].flavor
    string    Specification ID.
  dedicated_hosts.[N].product_id
    string    Product ID of the Workspace host.
  dedicated_hosts.[N].order_id
    string    Order ID of the Workspace host.
  dedicated_hosts.[N].resource_type
    string    Cloud service resource type.
  dedicated_hosts.[N].state
    string    Workspace host status. The value can be **available**, **fault**, or **released**.
  dedicated_hosts.[N].available_vcpus
    integer    Number of available vCPU cores on the Workspace host.
  dedicated_hosts.[N].available_memory
    integer    Available memory size of the Workspace host.
  dedicated_hosts.[N].instance_total
    integer    Total number of instances on the Workspace host.
  dedicated_hosts.[N].allocated_at
    string    Time when the Workspace host is assigned.
  dedicated_hosts.[N].released_at
    string    Time when the Workspace host is released.
  dedicated_hosts.[N].instance_uuids.[N]
    array<string>    UUID of the instance on the dedicated host.
  dedicated_hosts.[N].enterprise_project_id
    string    Enterprise project ID.
  dedicated_hosts.[N].project_id
    string    Project ID.
  total
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dedicated_hosts": [
    {
      "allocated_at": "2016-10-10T14:35:47Z",
      "auto_placement": "off",
      "available_memory": 1073201821,
      "available_vcpus": 20,
      "dedicated_host_id": "ab910cf0daebca90c4001",
      "host_properties": {
        "available_instance_capacities": [
          {
            "flavor": "h1.large"
          },
          {
            "flavor": "h1.2large"
          },
          {
            "flavor": "h1.4large"
          },
          {
            "flavor": "h1.8large"
          }
        ],
        "cores": 12,
        "host_type": "h1",
        "host_type_name": "High performance",
        "memory": 1073741824,
        "sockets": 2,
        "vcpus": 36
      },
      "instance_total": 2,
      "name": "high performance servers1",
      "product_id": "workspace.wdh.dg1.p02",
      "project_id": "9c53a566cb3443ab910cf0daebca90c4",
      "state": "available"
    },
    {
      "allocated_at": "2016-10-10T14:35:47Z",
      "auto_placement": "off",
      "available_memory": 1073101821,
      "available_vcpus": 20,
      "dedicated_host_id": "ab910cf0daebca90c4002",
      "host_properties": {
        "available_instance_capacities": [
          {
            "flavor": "h1.large"
          },
          {
            "flavor": "h1.2large"
          },
          {
            "flavor": "h1.4large"
          },
          {
            "flavor": "h1.8large"
          }
        ],
        "cores": 12,
        "host_type": "h1",
        "host_type_name": "High performance",
        "memory": 1073741824,
        "sockets": 2,
        "vcpus": 36
      },
      "instance_total": 3,
      "name": "high performance servers2",
      "product_id": "workspace.wdh.dg1.p02",
      "project_id": "9c53a566cb3443ab910cf0daebca90c4",
      "state": "available"
    }
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
