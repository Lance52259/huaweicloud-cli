# ListAvailableZones

Query the AZ list in the resource pool.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcserviceaccess/available-zones`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates the language information.
  --cloud_infra_id
    optional    string    query    Indicates the cloud resource pool ID.
  --limit
    optional    string    query    Indicates the start page number for pagination query.
  --name
    optional    string    query    Indicates the az name, which is used for fuzzy search. This parameter is optional.
  --start
    optional    string    query    Indicates the number of data records displayed on each page during pagination query.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListAvailableZones --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListAvailableZones --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "cloud_infra_id": "value",
    "limit": "value",
    "name": "value",
    "start": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListAvailableZones --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "available_zones": [
    {
      "az_id": "3B2796AB138C3F818902A7755E438382",
      "cloud_infra_id": "FC_fc-te-1_",
      "extend_param": null,
      "has_clusters": true,
      "name": "az01",
      "status": "normal",
      "type": "FC"
    },
    {
      "az_id": "7E4DB7FEDF46321093CB39CA90CE4AA2",
      "cloud_infra_id": "FC_fc-te-1_",
      "extend_param": null,
      "has_clusters": true,
      "name": "az02",
      "status": "normal",
      "type": "FC"
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.
