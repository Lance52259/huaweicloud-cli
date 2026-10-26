# ListServersByHostId

Queries desktops of a Workspace host. This API is provided for the console.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/hosts/{{host_id}}/servers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    Workspace host ID.
  --limit
    optional    integer    query    Number of records displayed on each page.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --sort_field
    optional    string    query    Sorting field, which must be used together with **sort_type**.
    - **vcpu**: number of CPU cores.
    - **memory**: memory size.
  --sort_type
    optional    string    query    Sorting type, which defaults to ascending order. This parameter must be used together with **sort_field**.
    - **ASC**: ascending order.
    - **DESC**: descending order.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListServersByHostId --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListServersByHostId --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListServersByHostId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  servers.[N].type
    string    Type. **render-desktop** indicates the rendering desktop, and **wdh-desktop** indicates the dedicated host desktop.
  servers.[N].created
    string    Creation time.
  servers.[N].desktop_id
    string    Desktop ID.
  servers.[N].desktop_product_id
    string    Desktop package ID.
  servers.[N].computer_name
    string    Machine name.
  servers.[N].status
    string    Machine status.
  servers.[N].tenant_id
    string    Tenant ID.
  servers.[N].updated
    string    Update time.
  servers.[N].task_state
    string    Task status.
  servers.[N].image_id
    string    Image ID.
  servers.[N].image_name
    string    Image name.
  servers.[N].vcpu
    integer    Number of vCPUs.
  servers.[N].memory
    integer    Memory size, in MB.
  servers.[N].ip_addresses.[N]
    array<string>    IP address.
  servers.[N].availability_zone
    string    Region.
  servers.[N].process
    integer    Desktop task progress. The value ranges from 0 to 100, or is **null**. **null** indicates that there is no task on the desktop. The value from 0 to 100 indicates the task progress percentage.
  total
    integer    Total number of computer instances.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "servers": [
    {
      "availability_zone": "cn-north-7c",
      "computer_name": "new-server-test",
      "created": "2012-09-07T16:56:37Z",
      "desktop_id": "05184ba3-00ba-4fbc-b7a2-03b62b884931",
      "image_id": "1ce5800a-e487-4c1b-b264-3353a39e2b4b",
      "ip_addresses": [
        "172.16.112.218",
        "192.168.0.215"
      ],
      "status": "ACTIVE",
      "task_state": "",
      "tenant_id": "openstack",
      "type": "render-desktop",
      "updated": "2012-09-07T16:56:37Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
