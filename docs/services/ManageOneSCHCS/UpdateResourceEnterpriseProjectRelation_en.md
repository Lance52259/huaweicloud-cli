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

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS UpdateResourceEnterpriseProjectRelation --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateResourceEnterpriseProjectRelation --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS UpdateResourceEnterpriseProjectRelation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failResourceIds": []
}
```

## Common Error Codes

No built-in error code data for this service.
