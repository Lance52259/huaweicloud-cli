# BatchDeleteMembers

This API is used to remove backend servers from the specified backend server group in batches. You can remove up to 200 backend servers at a time from a backend server group.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/pools/{{pool_id}}/members/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_id
    required    string    path    **Definition**: Specifies the backend server group ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --members.[N].address
    optional    string    body    **Definition**: Specifies the IP address bound to the backend server.
    
    **Constraints**:
    + **address** and **protocol_port** must be passed at the same time.
    + **id** cannot be passed together with **address** and **protocol_port**.
    
    **Range**: N/A
    
    **Default value**: N/A
  --members.[N].id
    optional    string    body    **Definition**: Specifies the ID of the backend server to be deleted.
    
    **Constraints**: If **id** is passed, other parameters cannot be specified. Otherwise, an error will be reported.
    
    **Range**: N/A
    
    **Default value**: N/A
    
    > The value of this parameter is not the ID of the server but an ID automatically generated for the backend server that has already been associated with the load balancer.
  --members.[N].protocol_port
    optional    integer    body    **Definition**: Specifies the port used by the backend server to receive requests.
    
    **Constraints**:
    + **address** and **protocol_port** must be passed at the same time.
    + **id** cannot be passed together with **address** and **protocol_port**.
    + This parameter can be set to **0**, which is used to remove a backend server from its backend server group with **any_port_enable** set to **true**.
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

1. Run `hcloud ELB BatchDeleteMembers/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB BatchDeleteMembers/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "members": [
      {
        "address": "value",
        "id": "value",
        "protocol_port": 1
      }
    ]
  },
  "path": {
    "pool_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ELB BatchDeleteMembers/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  members.[N].id
    string    **Definition**: Specifies the backend server ID.
    
    **Range**: N/A
    > The value of this parameter is not the ID of the server but an ID automatically generated for the backend server that is associated with the load balancer.
  members.[N].ret_status
    string    **Definition**: Specifies the status of deleting the backend server. 
    
    **Range**:
    + **successful**: The backend server is deleted.
    + **not found**: The backend server does not exist.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "members": [
    {
      "id": "141a8dea-b3f9-4fed-a1e2-30678f53de0b",
      "ret_status": "not found"
    },
    {
      "id": "14d0a82b-fcc2-4ce8-aac8-96d86a7973e4",
      "ret_status": "successful"
    }
  ],
  "request_id": "db97a1d3c5ee386729dc00e4df1d5708"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
