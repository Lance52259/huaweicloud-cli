# ListClusterPort

This API is used to list all cluster ports in the current cluster.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/cluster/{{cluster_id}}/port`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
```

## Examples

```bash
hcloud CPCS ListClusterPort --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Number of ports.
  result.[N].id
    string    uuid
  result.[N].cluster_id
    string    ID of the cluster to which the port belongs.
  result.[N].elb_id
    string    ELB ID of the tenant.
  result.[N].elb_ip
    string    ELB IP address of the tenant.
  result.[N].mode
    string    **PROXY**: proxy mode port
    **TUNNEL**: user-defined port in tunnel mode
    **TUNNEL_FIXED**: fixed tunnel port in tunnel mode
  result.[N].listener_port
    integer    ELB listening port.
  result.[N].listener_id
    string    ELB listener ID.
  result.[N].server_group_port
    integer    Service port of the backend server bound to the backend server group.
  result.[N].server_group_id
    string    Backend server group ID.
  result.[N].project_id
    string    Project ID.
  result.[N].validate_time
    string    Last verification time.
  result.[N].wrong
    boolean    Whether the resource is abnormal.
    This API is used by CPCS to perform operations on the ELB of a tenant. Tenants can perform operations on the port mapping created by CPCS. CPCS provides a detection API to check whether the listening port created by CPCS is correct.
  result.[N].wrong_msg
    string    If the port is incorrect, that is, **wrong=true**, the value indicates the incorrect description of the field.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "cluster_id": "string",
      "elb_id": "string",
      "elb_ip": "string",
      "id": "string",
      "listener_id": "string",
      "listener_port": 0,
      "mode": "PROXY",
      "project_id": "string",
      "server_group_id": "string",
      "server_group_port": 0,
      "validate_time": "2025-07-15 17:29:59",
      "wrong": true,
      "wrong_msg": "Incorrect number of backend servers in the backend service group."
    },
    {
      "cluster_id": "string",
      "elb_id": "string",
      "elb_ip": "string",
      "id": "string",
      "listener_id": "string",
      "listener_port": 0,
      "mode": "PROXY",
      "project_id": "string",
      "server_group_id": "string",
      "server_group_port": 0,
      "validate_time": "2025-07-15 17:29:59",
      "wrong": true,
      "wrong_msg": "Incorrect number of backend servers in the backend service group."
    }
  ],
  "total_num": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
