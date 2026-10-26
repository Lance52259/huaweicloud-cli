# ExportFCEcsList

Export ECS list of a tenant.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcecs/servers/export-file`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --locale
    required    string    query    Indicatest the language used in the exported filed. The value can be zh_CN and en_US.
  --available_zone_id
    optional    string    body    Indicates the AZ ID.
  --cloud_infra_id
    optional    string    body    Indicates the cloud resource pool ID.
  --cluster_id
    optional    string    body    Indicates the ClusterId.
  --end_page
    optional    string    body    Indicates the end page number. This parameter is delivered only when part of the ECS list is exported.
  --id
    optional    string    body    Indicates the ECS ID.
  --ids.[N]
    optional    array<string>    body    Indicates the ECS IDs. If this paramemter is set, the parameters, except cloud_infra_id, do not take effect.
  --ip
    optional    string    body    Indicates the IP address of the ECS.
  --name
    optional    string    body    Indicates the ECS name.
  --page_size
    optional    string    body    Indicates the number of ECSs on each page. This parameter is delivered only when part of the ECS list is exported. The default value is 10.
  --start_page
    optional    string    body    Indicates the start page. The start_page and end_page parameters must be set at the same time. If the value of start_page is null, the value of end_page must be null at the same time. When the values of both start_page and end_page are null, information about all ECSs is exported.
  --status
    optional    string    body    Indicates the ECS status.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ExportFCEcsList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ExportFCEcsList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "available_zone_id": "value",
    "cloud_infra_id": "value",
    "cluster_id": "value",
    "end_page": "value",
    "id": "value",
    "ids": [
      {}
    ],
    "ip": "value",
    "name": "value",
    "page_size": "value",
    "start_page": "value",
    "status": "value"
  },
  "query": {
    "locale": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ExportFCEcsList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "exportFilePath": "--report--export--VM_2017-11-22_18-01-34_B831002D74B00510C5E8294C88BCB3D0_ZH.xlsx",
  "nextMarker": null
}
```

## Common Error Codes

No built-in error code data for this service.
