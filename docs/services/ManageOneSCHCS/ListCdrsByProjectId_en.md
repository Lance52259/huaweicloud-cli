# ListCdrsByProjectId

Used to query SDR data of a specified resource space.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/metering/v3.0/service/{{project_id}}/cdrs`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --x-language
    optional    string    header    Language information.
  --end_time
    required    string    query    End time. The value is a local time in the format of yyyy-mm-dd hh:mm:ss.
  --start_time
    required    string    query    Start time. The value is a local time in the format of yyyy-mm-dd hh:mm:ss.
  --time_zone
    required    string    query    Time zone, for example, Asia/Shanghai.
  --limit
    optional    string    query    Maximum number of items displayed on each page. The value ranges from 1 to 200.
  --start
    optional    string    query    Start position for pagination query. The default value is 0. The value ranges from 0 to 2147483646.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListCdrsByProjectId --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListCdrsByProjectId --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": "value",
    "start": "value",
    "start_time": "value",
    "time_zone": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListCdrsByProjectId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cdrs": [
    {
      "accumulateFactorName": "Duration",
      "accumulateFactorValue": "3600",
      "active": false,
      "azCode": "fsp192167230.type1",
      "batchId": null,
      "bssParams": null,
      "chargeModeParams": "",
      "cloudInfraId": null,
      "cloudServiceTypeCode": "hws.service.type.evs",
      "createdAt": null,
      "duration": 0,
      "endTime": 1631894400000,
      "enterpriseProjectID": "",
      "ext1": null,
      "ext2": null,
      "ext3": null,
      "extendParams": null,
      "flag": 0,
      "hashCode": null,
      "id": "024c4906-3800-46c1-91aa-b64fbec789ec",
      "meterId": "10",
      "meterUniqueKey": "5a66785c-5ebc-4d8e-8923-1b35c5e81c39",
      "meterWays": "hour",
      "oriEndTime": null,
      "oriStartTime": null,
      "originRecord": null,
      "parentResource": "",
      "price": "10",
      "projectHashCode": 981614550,
      "recordType": "20",
      "regionCode": "cn-global-192167230",
      "resTenantId": null,
      "resourceDisplayName": "SC_36volume5828",
      "resourceId": "a6b74693-d848-49b5-94a8-fef3becf7883",
      "resourceSpecCode": "IPSAN",
      "resourceTypeCode": "hws.resource.type.volume",
      "rootResource": "",
      "serviceHashCode": -1232107369,
      "startTime": 1631840400000,
      "tag": "",
      "timeStamp": 1631844900000,
      "upperVdcId": "5d809187-8e48-4695-b678-600a53bd40c1",
      "usageValue": "10",
      "userId": "fd5a51bf49b14f16bce3b399591210cb",
      "vdcId": "5d809187-8e48-4695-b678-600a53bd40c1"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
