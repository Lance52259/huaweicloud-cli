# ValidateTagPermissions

Authenticate permissions of users to bind or unbind resources from tags. This interface is used to check the permissions of users before resources are bound or unbound from tags.
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/tag/v3.0/tags/authen`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --user_id
    required    string    body    Indicates the user ID on the operation plane. The value can contain a maximum of 36 characters.
  --bind_tags.[N].key
    optional    string    body    Indicates the tag key. The value can contain a maximum of 36 characters.
  --bind_tags.[N].value
    optional    string    body    Indicates the tag value. The value can contain a maximum of 43 characters..
  --cloud_infra_id
    optional    string    body    Indicates the ID of the resource pool where the resource instance resides. The value can contain a maximum of 36 characters.
  --project_id
    optional    string    body    Indicates the ID of the project to which the resource instance belongs. The value can contain a maximum of 36 characters.
  --region_id
    optional    string    body    Indicates the ID of the region where the resource instance resides. The value can contain a maximum of 36 characters.
  --resource_id
    optional    string    body    Indicates the associated resource ID. The value can contain a maximum of 36 characters.
  --unbind_tags.[N].key
    optional    string    body    Indicates the tag key. The value can contain a maximum of 36 characters.
  --unbind_tags.[N].value
    optional    string    body    Indicates the tag value. The value can contain a maximum of 43 characters..
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ValidateTagPermissions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ValidateTagPermissions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bind_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "cloud_infra_id": "value",
    "project_id": "value",
    "region_id": "value",
    "resource_id": "value",
    "unbind_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "user_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ValidateTagPermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
