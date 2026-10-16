# ListAvailableZones

Query the AZ list in the resource pool.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcserviceaccess/available-zones`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud ManageOneSCHCS ListAvailableZones --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListAvailableZones --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud ManageOneSCHCS ListAvailableZones --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
