# CountCSMCIInstances

Query the number of instances of a specified CI type.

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
- Request: `GET /rest/cmdb/v1/instances/{{className}}/statistics`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --className
    required    string    path    Indicates the CI type name.
  --condition
    optional    string    query    Indicates the query criteria. A maximum of 81920 characters are allowed as restricted by Http Header.Condition example, "constraint":[{"simple":{"name":"incharger","value":"ManageOne","operator":"equal"}},{"logOp":"and","simple":{"caseSensitive":false,"name":"name","value":"B080-Cabinet01","operator":"equal"}}]. Field description, Condition (keyword), Constraint (keyword), Simple (keyword), logOp (criterion connector. The value can be and or or.), name (name of a resource attribute), value (attribute value), operator (The value can be equal, not equal, contain, not contain, in, not in, is null, not null or other.) Condition description, {"simple":{"name":"incharger","value":"ManageOne","operator":"equal"}} This condition is used to query data whose attribute is charger and attribute value is ManageOne. {"logOp":"and","simple":{"caseSensitive":false,"name":"name","value":"B080-Cabinet01","operator":"equal"}} This condition is used to query data whose attribute is name and attribute value is B080-Cabinet01. "caseSensitive":false," indicates that the attribute value is case-insensitive. "logOp":"and" indicates that returned data is the intersection of this query result and the previous query result.
```

## Examples

```bash
hcloud ManageOneOCHCS CountCSMCIInstances --cli-profile=profileName --className=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1
}
```

## Common Error Codes

No built-in error code data for this service.
