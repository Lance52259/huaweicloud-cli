# ModifyRegion

Modify a region based on region seq_id.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{'name':'cn-global-1'}" -X PUT "https://{endpoint}/silvan/rest/v1.0/regions/{seq_id}"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /silvan/rest/v1.0/regions/{{seq_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --seq_id
    required    integer    path    seq_id of region
  --name
    required    string    body    Region Name, The value is a string of 1 to 100 characters without < or >
  --domainType
    optional    string    body    The region OB information, The value is a string of 0 to 100 characters without < or >
  --type
    optional    string    body    Indicates the region type. Value private indicates a private region. Value public indicates a public region.
```

## Examples

1. Run `hcloud ManageOneSCHCS ModifyRegion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyRegion --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "domainType": "value",
    "name": "value",
    "type": "value"
  },
  "path": {
    "seq_id": 1
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyRegion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

No built-in error code data for this service.
