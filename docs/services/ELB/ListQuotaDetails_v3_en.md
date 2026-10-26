# ListQuotaDetails

This API is used to query the current and used quotas of resources related to a load balancer.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/quotas/details`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --quota_key
    optional    array<string>    query    **Definition**: Specifies the quota type. Multiple values can be used for query in the format of *quota_key=xxx&quota_key=xxx*.
    **Constraints**: N/A
    **Range**:
    - **loadbalancer**: load balancer quota
    - **listener**: listener quota
    - **ipgroup**: IP address group quota
    - **pool**: backend server group quota
    - **member**: backend server quota
    - **healthmonitor**: health check quota
    - **l7policy**: forwarding policy quota
    - **certificate**: certificate quota
    - **security_policy**: custom security policy quota
    - **listeners_per_loadbalancer**: listeners per load balancer
    - **listeners_per_pool**: listeners per backend server group
    - **members_per_pool**: backend servers per backend server group
    - **condition_per_policy**: forwarding conditions of all forwarding rules in a forwarding policy
    - **ipgroup_bindings**: listeners that can be associated with an IP address group
    - **ipgroup_max_length**: IP entries that can be added to an IP address group
    - **ipgroups_per_listener**: IP address groups that can be associated with a listener
    - **pools_per_l7policy**: backend server groups that can be associated with a forwarding policy
    - **l7policies_per_listener**: forwarding policies that can be configured for a listener
    - **free_instance_members_per_pool**: free backend servers that can be added to a backend server group
    - **free_instance_listeners_per_loadbalancer**: free listeners that can be added to a load balancer
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListQuotaDetails/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListQuotaDetails/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "quota_key": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListQuotaDetails/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  quotas.[N].quota_key
    string    **Definition**: Specifies the quota type.
    
    **Range**:
    - **loadbalancer**: load balancer quota
    - **listener**: listener quota
    - **ipgroup**: IP address group quota
    - **pool**: backend server group quota
    - **member**: backend server quota
    - **healthmonitor**: health check quota
    - **l7policy**: forwarding policy quota
    - **certificate**: certificate quota
    - **security_policy**: custom security policy quota
    - **listeners_per_loadbalancer**: listeners per load balancer
    - **listeners_per_pool**: listeners per backend server group
    - **members_per_pool**: backend servers per backend server group
    - **condition_per_policy**: forwarding conditions of all forwarding rules in a forwarding policy
    - **ipgroup_bindings**: listeners that can be associated with an IP address group
    - **ipgroup_max_length**: IP entries that can be added to an IP address group
    - **ipgroups_per_listener**: IP address groups that can be associated with a listener
    - **pools_per_l7policy**: backend server groups that can be associated with a forwarding policy
    - **l7policies_per_listener**: forwarding policies that can be configured for a listener
    - **free_instance_members_per_pool**: free backend servers that can be added to a backend server group
    - **free_instance_listeners_per_loadbalancer**: free listeners that can be added to a load balancer
  quotas.[N].quota_limit
    integer    **Definition**: Specifies the total quota.
    
    **Range**:
    + If the value is greater than or equal to 0, it indicates the current quota.
    + **-1** indicates that the quota is not limited.
  quotas.[N].used
    integer    **Definition**: Specifies the used quota.
    
    **Range**: greater than or equal to 0
  quotas.[N].unit
    string    **Definition**: Specifies the quota unit.
    
    **Range**: **count**, indicating the number of resources
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": [
    {
      "quota_key": "members_per_pool",
      "quota_limit": 1000,
      "unit": "count",
      "used": 992
    },
    {
      "quota_key": "security_policy",
      "quota_limit": 50,
      "unit": "count",
      "used": 11
    },
    {
      "quota_key": "ipgroup_max_length",
      "quota_limit": 300,
      "unit": "count",
      "used": 3
    },
    {
      "quota_key": "listener",
      "quota_limit": 1500,
      "unit": "count",
      "used": 803
    },
    {
      "quota_key": "pool",
      "quota_limit": 5000,
      "unit": "count",
      "used": 1009
    },
    {
      "quota_key": "certificate",
      "quota_limit": -1,
      "unit": "count",
      "used": 608
    },
    {
      "quota_key": "loadbalancer",
      "quota_limit": 100000,
      "unit": "count",
      "used": 752
    },
    {
      "quota_key": "ipgroup",
      "quota_limit": 1000,
      "unit": "count",
      "used": 11
    },
    {
      "quota_key": "ipgroup_bindings",
      "quota_limit": 50,
      "unit": "count",
      "used": 2
    },
    {
      "quota_key": "member",
      "quota_limit": 10000,
      "unit": "count",
      "used": 3022
    },
    {
      "quota_key": "listeners_per_loadbalancer",
      "quota_limit": 50,
      "unit": "count",
      "used": 0
    },
    {
      "quota_key": "l7policy",
      "quota_limit": 2000,
      "unit": "count",
      "used": 148
    },
    {
      "quota_key": "healthmonitor",
      "quota_limit": -1,
      "unit": "count",
      "used": 762
    },
    {
      "quota_key": "ipgroups_per_listener",
      "quota_limit": 10,
      "unit": "count",
      "used": 5
    },
    {
      "quota_key": "pools_per_l7policy",
      "quota_limit": 100,
      "unit": "count",
      "used": 5
    },
    {
      "quota_key": "l7policies_per_listener",
      "quota_limit": 100,
      "unit": "count",
      "used": 5
    },
    {
      "quota_key": "free_instance_members_per_pool",
      "quota_limit": 50,
      "unit": "count",
      "used": 17
    },
    {
      "quota_key": "free_instance_listeners_per_loadbalancer",
      "quota_limit": 10,
      "unit": "count",
      "used": 4
    }
  ],
  "request_id": "a396ad8e282d69d1afec6d437fe93c2d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
