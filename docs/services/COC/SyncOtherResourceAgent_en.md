# SyncOtherResourceAgent

Synchronize offline IDC resource agent information.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/other-resources/uniagent/sync`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resource_infos.[N].id
    optional    string    body    the ID stored in coc-cmdb for the resource.
  --resource_infos.[N].region_id
    optional    string    body    the region ID to which the resource belongs.
  --resource_infos.[N].resource_id
    optional    string    body    resource id.
  --vendor
    optional    string    body    Cloud service providers.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC SyncOtherResourceAgent --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC SyncOtherResourceAgent --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "resource_infos": [
      {
        "id": "string",
        "region_id": "string",
        "resource_id": "string"
      }
    ],
    "vendor": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC SyncOtherResourceAgent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    task id.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "ed0e78ed-91ee-4ef1-ad9f-39daea9cd352"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
