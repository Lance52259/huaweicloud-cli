# ListLoadbalancerFeature

This API is used to query the feature configurations of a load balancer.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/features`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --loadbalancer_id
    required    string    path    **Definition**: Specifies the load balancer ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

```bash
hcloud ELB ListLoadbalancerFeature/v3 --cli-profile=profileName --project_id=value --loadbalancer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  features.[N].feature
    string    **Definition**: Specifies the feature name.
    
    **Range**: N/A
  features.[N].type
    string    **Definition**: Specifies the type of the feature configuration value. For example, **INT** indicates an integer.
    
    **Range**: N/A
  features.[N].value
    string    **Definition**: Specifies the feature value. For example, the value **true** or **false** indicates that the feature is enabled or disabled. The feature value of the quota is an integer, indicating that the quota is limited.
    
    **Range**: N/A
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "features": [
    {
      "feature": "update_elastic_flavor",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "tcpssl",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "dnat_forward_mode_enable",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "upgrade_l4_resource_package",
      "type": "BOOL",
      "value": "false"
    },
    {
      "feature": "upgrade_l7_resource_package",
      "type": "BOOL",
      "value": "false"
    },
    {
      "feature": "l7policy_cors",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "l7policy_traffic_limit",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "listener_qos",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "l7_traffic_mirror",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "traffic_mirror_enable",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "nat64_enable",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "multi_eip",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "multi_vip",
      "type": "BOOL",
      "value": "true"
    }
  ],
  "request_id": "d8e8d908-1f54-46da-b254-45203bc1115d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
