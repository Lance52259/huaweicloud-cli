# ListPapServiceActions

get policy detail.

call the sample for curl:
```
curl -i -k -H 'Accept:application/json' -H 'Content-Type:application/json;charset=utf8' -H "x-auth-token:$token" -X GET https:/ip:port/rest/vdc/v3.0/PAP/services/{service_id}/actions
```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/PAP/services/{{service_id}}/actions`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --service_id
    required    string    path    service id
  --action_type
    optional    string    query    Domain ID that contains 1 to 36 characters.
  --domain_id
    optional    string    query    Domain ID, which can contain 1 to 36 characters. This parameter is mandatory for a user from ManageOne Operation Portal for Tenants.
  --resource
    optional    string    query    resource
  --status
    optional    string    query    status
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListPapServiceActions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListPapServiceActions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "service_id": "value"
  },
  "query": {
    "action_type": "value",
    "domain_id": "value",
    "resource": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListPapServiceActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "actions": [
    {
      "actionInfo": {
        "actionGroup": "Permissions",
        "actionType": "action",
        "app_name": "SC",
        "description": {
          "en-us": "View the resource list",
          "zh-cn": "View the resource list"
        },
        "link": {
          "en-us": "http://xxx",
          "zh-cn": "http://yyy"
        },
        "name": "moscapp:resource-cloud-resources:list",
        "order_no": 2101,
        "parent_id": "moscapp:resource-cloud-resources:console",
        "remark": {
          "en-us": "View all data under Resource List.",
          "zh-cn": "View all data under Resource List"
        },
        "scope": "all",
        "sm_role_group": [
          "sys_adm"
        ],
        "status": "Enabled",
        "vdc_level": 0,
        "version": "1.0"
      },
      "catalog": "2",
      "id": "64ab71394c214806850554b21a5b779d",
      "product": "ManageOne",
      "serviceId": "ccdd7ac5b7634873b2ac522b8e2bc6e7"
    }
  ],
  "projectActions": null
}
```

## Common Error Codes

No built-in error code data for this service.
