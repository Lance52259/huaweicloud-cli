# ShowCSMCIRelationInstance

Query the instances in a CI relationship.

**Interface SLA:**

|SLA|Definition|
|-----|-----|
|Request success rate| ≥ 99.9%|
|Availability|Tier 1|
|Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
|Throughput|10 TPS|
|TP50 request latency|500 ms|
|TP99.9 request latency|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/cmdb/v1/instances/relations/{{relationName}}/{{instanceId}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --instanceId
    required    string    path    Indicates the CI relationship instance ID.
  --relationName
    required    string    path    Indicates the CI relationship name.
  --contentSelector
    optional    string    query    Indicates the to-be-returned field. By default, all fields are returned in the ["attr1","attr2"] format.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowCSMCIRelationInstance --cli-profile=profileName --instanceId=value --relationName=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "477358DD0E473C49BD7E0B739233E959",
  "last_Modified": 1584430633176,
  "relation_Id": 1036,
  "relation_Name": "M_VMUsesFlavor",
  "source_Instance_Id": "477358DD0E473C49BD7E0B739233E959",
  "target_Instance_Id": "73B12DAC36CC35CBA8E4D319E1E33359"
}
```

## Common Error Codes

No built-in error code data for this service.
