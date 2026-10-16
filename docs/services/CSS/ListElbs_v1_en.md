# ListElbs

Display the ELBv3 load balancers supported by the query cluster.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/loadbalancers`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Specify the cluster ID to be queried.
```

## Examples

```bash
hcloud CSS ListElbs/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  loadbalancers.[N].id
    string    Specifies the ID of a load balancer.
  loadbalancers.[N].name
    string    Specifies the name of a load balancer.
  loadbalancers.[N].l7_flavor_id
    string    Layer 7 protocol ID.
  loadbalancers.[N].ip_target_enable
    boolean    Whether to enable cross-VPC backend.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "loadbalancers": [
    {
      "id": "5d45faad-6cb3-479b-96b8-3e2de0cc6268",
      "ip_target_enable": true,
      "l7_flavor_id": "9c8c2425-e061-4bf8-ac65-cd1db92b18e1",
      "name": "elb-css"
    },
    {
      "id": "5d45faad-6cb3-479b-96b8-3e2de0cc6269",
      "ip_target_enable": true,
      "l7_flavor_id": "9c8c2425-e061-4bf8-ac65-cd1db92b18e1",
      "name": "elb-b832"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
