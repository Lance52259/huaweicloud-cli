# UpdateResourceEnterpriseProjectRelation

Updating the Relationship Between Resources and Quota Units.

The sample for curl:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxx" -H 'Content-Type:application/json;charset=utf8' -X PUT -d'{json}' https://accessip:port/rest/resource-lifecycle/v3.0/enterprise_projects/{enterprise_project_id}}/resource
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/resource-lifecycle/v3.0/enterprise_projects/{{enterprise_project_id}}/resource`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --enterprise_project_id
    required    string    path    Indicates quota units id.
  --resources.[N].action
    optional    string    body    Type of the operation to be performed.
  --resources.[N].cloud_infra_id
    optional    string    body    Indicates the resource pool ID.The ID can contain a maximum of 64 characters.
  --resources.[N].created_at
    optional    string    body    Time when the operation is performed.
  --resources.[N].region_id
    optional    string    body    Indicates the region ID.
  --resources.[N].resource_id
    optional    string    body    Indicates the resource ID.
```

## Examples

1. Run `hcloud ManageOneSCHCS UpdateResourceEnterpriseProjectRelation --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateResourceEnterpriseProjectRelation --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "resources": [
      {
        "action": "value",
        "cloud_infra_id": "value",
        "created_at": "value",
        "region_id": "value",
        "resource_id": "value"
      }
    ]
  },
  "path": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateResourceEnterpriseProjectRelation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failResourceIds": []
}
```

## Common Error Codes

No built-in error code data for this service.
