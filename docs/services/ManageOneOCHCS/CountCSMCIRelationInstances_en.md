# CountCSMCIRelationInstances

Query the number of instances for a type relationship meeting criteria.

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
- Request: `GET /rest/cmdb/v1/instances/relations/{{relationName}}/statistics`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --relationName
    required    string    path    Indicates the CI relationship name.
  --condition
    optional    string    query    Indicates the query criteria. A maximum of 81920 characters are allowed as restricted by Http Header. Condition example, [{"simple":{"name":"source_Instance_Id","value":"C726DF8E2E8446FDA17D6D3B7C495DFF","operator":"equal"}},{"logOp":"and","simple":{"caseSensitive":false,"name":"target_Instance_Id","value":"59DBFB6123593CC585841CAE0A4F4844","operator":"equal"}}]. Field description, Condition (keyword), Constraint (keyword), Simple (keyword), logOp (criterion connector. The value can be and or or.), name (name of a resource attribute), value (attribute value), operator (The value can be equal, not equal, contain, not contain, in, not in, is null, not null or other.) Condition description, {"simple":{"name":"source_Instance_Id","value":"C726DF8E2E8446FDA17D6D3B7C495DFF","operator":"equal"}} This condition is used to query data whose attribute is source_Instance_Id and attribute value is C726DF8E2E8446FDA17D6D3B7C495DFF. {"logOp":"and","simple":{"caseSensitive":false,"name":"target_Instance_Id","value":"59DBFB6123593CC585841CAE0A4F4844","operator":"equal"}} This condition is used to query data whose attribute is target_Instance_Id and attribute value is 59DBFB6123593CC585841CAE0A4F4844. "caseSensitive":false," indicates that the attribute value is case-insensitive. "logOp":"and" indicates that returned data is the intersection of this query result and the previous query result.
```

## Examples

```bash
hcloud ManageOneOCHCS CountCSMCIRelationInstances --cli-profile=profileName --relationName=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 895
}
```

## Common Error Codes

No built-in error code data for this service.
