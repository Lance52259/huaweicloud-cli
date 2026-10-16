# UpdateEnterpriseProjectQuotas

Modify the quota of an quota unit.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://ip:port/rest/vdc/v3.2/enterprise-projects/{enterprise_project_id}/quotas"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/vdc/v3.2/enterprise-projects/{{enterprise_project_id}}/quotas`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --enterprise_project_id
    required    string    path    Quota unit ID.
  --services.[N].quotas.[N].az_id
    required    string    body    AZ ID.
  --services.[N].quotas.[N].cloud_infra_id
    required    string    body    Cloud infra ID.
  --services.[N].quotas.[N].parent_id
    required    string    body    Parent resource ID.
  --services.[N].quotas.[N].quota_limit
    required    integer    body    Quota.
  --services.[N].quotas.[N].region_id
    required    string    body    Region ID.
  --services.[N].quotas.[N].resource_id
    required    string    body    Resource ID.
  --services.[N].service_id
    required    string    body    Service ID.
```

## Examples

1. Run `hcloud ManageOneSCHCS UpdateEnterpriseProjectQuotas --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateEnterpriseProjectQuotas --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "services": [
      {
        "quotas": [
          {
            "az_id": "value",
            "cloud_infra_id": "value",
            "parent_id": "value",
            "quota_limit": 1,
            "region_id": "value",
            "resource_id": "value"
          }
        ],
        "service_id": "value"
      }
    ]
  },
  "path": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateEnterpriseProjectQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
