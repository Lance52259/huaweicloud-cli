# ListServersByHostId

Queries desktops of a Workspace host. This API is provided for the console.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/hosts/{{host_id}}/servers`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Workspace ListServersByHostId --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListServersByHostId --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud Workspace ListServersByHostId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
