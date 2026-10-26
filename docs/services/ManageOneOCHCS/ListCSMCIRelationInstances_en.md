# ListCSMCIRelationInstances

Query all instances of a type of relationships by criteria.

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
- Request: `GET /rest/cmdb/v1/instances/relations/{{relationName}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --relationName
    required    string    path    Indicates the CI relationship name.
  --condition
    optional    string    query    Indicates the query criteria. A maximum of 81920 characters are allowed as restricted by Http Header.Condition example, [{"simple":{"name":"source_Instance_Id","value":"C726DF8E2E8446FDA17D6D3B7C495DFF","operator":"equal"}},{"logOp":"and","simple":{"caseSensitive":false,"name":"target_Instance_Id","value":"59DBFB6123593CC585841CAE0A4F4844","operator":"equal"}}]. Field description, Condition (keyword), Constraint (keyword), Simple (keyword), logOp (criterion connector. The value can be and or or.), name (name of a resource attribute), value (attribute value), operator (The value can be equal, not equal, contain, not contain, in, not in, is null, not null or other.) Condition description, {"simple":{"name":"source_Instance_Id","value":"C726DF8E2E8446FDA17D6D3B7C495DFF","operator":"equal"}} This condition is used to query data whose attribute is source_Instance_Id and attribute value is C726DF8E2E8446FDA17D6D3B7C495DFF. {"logOp":"and","simple":{"caseSensitive":false,"name":"target_Instance_Id","value":"59DBFB6123593CC585841CAE0A4F4844","operator":"equal"}} This condition is used to query data whose attribute is target_Instance_Id and attribute value is 59DBFB6123593CC585841CAE0A4F4844. "caseSensitive":false," indicates that the attribute value is case-insensitive. "logOp":"and" indicates that returned data is the intersection of this query result and the previous query result.
  --contentSelector
    optional    string    query    Indicates the to-be-returned field. By default, all fields are returned in the ["attr1","attr2"] format.
  --count
    optional    boolean    query    Indicates whether to count the number of instances. The default value is true.Reserved field. Currently, query by condition is not supported.
  --orderBy
    optional    string    query    Indicates the sequencing method. The format is [{"field":"attr1","asc":true}].When data is queried by page, you are advised to set this parameter to determine the sorting field and order to ensure that the data is returned in sequence.
  --pageNo
    optional    integer    query    Indicates the page number. The default value is 1.
  --pageSize
    optional    integer    query    Indicates the page size. The default value is 20.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListCSMCIRelationInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListCSMCIRelationInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "relationName": "value"
  },
  "query": {
    "condition": "value",
    "contentSelector": "value",
    "count": true,
    "orderBy": "value",
    "pageNo": 1,
    "pageSize": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListCSMCIRelationInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "currentPage": 1,
  "objList": [
    {
      "id": "C726DF8E2E8446FDA17D6D3B7C495D00",
      "last_Modified": 1496321202457,
      "relation_Id": 1011,
      "relation_Name": "M_RoomContainsRack",
      "resId": "C726DF8E2E8446FDA17D6D3B7C495D11",
      "source_Instance_Id": "C726DF8E2E8446FDA17D6D3B7C495DFF",
      "target_Instance_Id": "C726DF8E2E8446FDA17D6D3B7C495D11"
    }
  ],
  "pageSize": 20,
  "totalNum": 1,
  "totalPageNo": 1
}
```

## Common Error Codes

No built-in error code data for this service.
