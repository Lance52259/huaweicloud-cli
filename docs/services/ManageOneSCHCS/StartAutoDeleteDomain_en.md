# StartAutoDeleteDomain

Start automatic domain delete task. 

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X DELETE "https://ip:port/rest/vdc/v3.0/domains/{domain_id}?scene=pwdVerify&proof=123"
```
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
- Request: `DELETE /rest/vdc/v3.0/domains/{{domain_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Domain Id
  --proof
    optional    string    query    Secondary Check Code
  --scene
    optional    string    query    Verify scene, such as pwdVerify
  --type
    optional    string    query    Tenant type. AGENCY: indicates an agent tenant. This parameter is mandatory when an agent tenant is deleted.
```

## Examples

1. Run `hcloud ManageOneSCHCS StartAutoDeleteDomain --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS StartAutoDeleteDomain --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "proof": "value",
    "scene": "value",
    "type": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS StartAutoDeleteDomain --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
