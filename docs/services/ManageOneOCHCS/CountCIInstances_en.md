# CountCIInstances

Query the number of instances in a specified CI class.

 **Interface SLA:**

 |SLA|Definition|
 |-----|-----|
 |Request success rate| ≥ 99.9%|
 |Availability|Tier1|
 |Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
 |Throughput|30 times/minute|
 |TP50 request latency|1000 ms|
 |TP99.9 request latency|2000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/tenant-resource/v1/instances/{{class-name}}/statistics`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --class-name
    required    string    path    Indicates the name of a resource class. The value is selected from resource types provided in  *Resources* *Northbound* *Model*.
  --condition
    optional    string    query    Indicates the query criteria. A maximum of 81920 characters are allowed as restricted by Http Header.Condition example, "constraint":[{"simple":{"name":"regionId","value":"C4CA4238A0B933828DCC509A6F75849B","operator":"equal"}},{"logOp":"and","simple":{"caseSensitive":false,"name":"name","value":"NGINX-0","operator":"equal"}}]. Field description, Condition (keyword), Constraint (keyword), Simple (keyword), logOp (criterion connector. The value can be and or or.), name (name of a resource attribute), value (attribute value), operator (The value can be equal, not equal, contain, not contain, in, not in, is null, not null or other.) Condition description, {"simple":{"name":"regionId","value":"C4CA4238A0B933828DCC509A6F75849B","operator":"equal"}} This condition is used to query data whose attribute is charger and attribute value is ManageOne. {"logOp":"and","simple":{"caseSensitive":false,"name":"name","value":"NGINX-0","operator":"equal"}} This condition is used to query data whose attribute is name and attribute value is NGINX-0. "caseSensitive":false," indicates that the attribute value is case-insensitive. "logOp":"and" indicates that returned data is the intersection of this query result and the previous query result..
```

## Examples

```bash
hcloud ManageOneOCHCS CountCIInstances --cli-profile=profileName --class-name=value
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
