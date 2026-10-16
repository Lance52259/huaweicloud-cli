# ShowVpcepConnection

This API is used to obtain a VPC endpoint connection.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/vpcepservice/connections`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster you want to query.
  --limit
    optional    integer    query    Number of task to be queried. The default value is 10, indicating that the information about 10 tasks is queried at a time.
  --offset
    optional    integer    query    The start value of the query. The default value is 1, indicating that the query starts from the first task.
```

## Examples

```bash
hcloud CSS ShowVpcepConnection/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  connections.[N].id
    string    Endpoint ID.
  connections.[N].status
    string    Endpoint status.
    - **accepted**: The VPC endpoint connection is enabled.
    - **rejected**: The VPC endpoint connection is disabled.
  connections.[N].maxSession
    string    Maximum number of connections.
  connections.[N].specificationName
    string    Endpoint name.
  connections.[N].created_at
    string    Creation time. The format is **ISO8601: CCYY-MM-DDThh:mm:ss**.
  connections.[N].update_at
    string    Update time. The default value is **null**.
  connections.[N].domain_id
    string    Owner.
  connections.[N].vpcepIp
    string    Endpoint IPv4.
  connections.[N].vpcepIpv6Address
    string    Endpoint IPv6.
  connections.[N].vpcepDnsName
    string    The intranet domain name of the terminal node.
  vpcepUpdateSwitch
    boolean    Whether to update endpoints.
    - **true**: The VPC endpoint is enabled.
    - **false**: The VPC endpoint is disabled.
  total_count
    integer    Number of endpoints.
  vpcServiceName
    string    Endpoint service name.
  permissions.[N].id
    string    The ID of the permission.
  permissions.[N].permission
    string    permission details.
  permissions.[N].permission_type
    string    Endpoint service whitelist type.
  permissions.[N].created_at
    string    The time when the whitelist was added.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connections": [
    {
      "created_at": "2021-09-17T08:00:07Z",
      "domain_id": "domainID",
      "id": "connectionsID",
      "maxSession": "3000",
      "specificationName": "default",
      "status": "accepted",
      "update_at": null
    }
  ],
  "total_count": 1,
  "vpcepUpdateSwitch": "false"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
