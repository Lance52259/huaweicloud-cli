# ListCSMCIInstances

Query all instances of a specified CI type.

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
- Request: `GET /rest/cmdb/v1/instances/{{className}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --className
    required    string    path    Indicates the CI type name.
  --cloudId
    optional    string    query    Indicates the multilevel cloud nativeId.
  --condition
    optional    string    query    Indicates the query criteria. A maximum of 81920 characters are allowed as restricted by Http Header.Condition example, "constraint":[{"simple":{"name":"incharger","value":"ManageOne","operator":"equal"}},{"logOp":"and","simple":{"caseSensitive":false,"name":"name","value":"B080-Cabinet01","operator":"equal"}}]. Field description, Condition (keyword), Constraint (keyword), Simple (keyword), logOp (criterion connector. The value can be and or or.), name (name of a resource attribute), value (attribute value), operator (The value can be equal, not equal, contain, not contain, in, not in, is null, not null or other.) Condition description, {"simple":{"name":"incharger","value":"ManageOne","operator":"equal"}} This condition is used to query data whose attribute is charger and attribute value is ManageOne. {"logOp":"and","simple":{"caseSensitive":false,"name":"name","value":"B080-Cabinet01","operator":"equal"}} This condition is used to query data whose attribute is name and attribute value is B080-Cabinet01. "caseSensitive":false, indicates that the attribute value is case-insensitive. "logOp":"and" indicates that returned data is the intersection of this query result and the previous query result.
  --contentSelector
    optional    string    query    Indicates the to-be-returned field. By default, all fields are returned in the ["attr1","attr2"] format.
  --count
    optional    boolean    query    Reserved field, which is not supported currently.
  --groupName
    optional    string    query    Indicates the name of the group to which the returned attributes belong. The attribute of the group is not returned by default.Reserved field. Currently, query by condition is not supported.
  --orderBy
    optional    string    query    Indicates the sequencing method. The format is [{"field":"attr1","asc":true}].When data is queried by page, you are advised to set this parameter to determine the sorting field and order to ensure that the data is returned in sequence.
  --pageNo
    optional    integer    query    Indicates the page number. The default value is 1.
  --pageSize
    optional    integer    query    Indicates the page size. The default value is 20.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListCSMCIInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListCSMCIInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "className": "value"
  },
  "query": {
    "cloudId": "value",
    "condition": "value",
    "contentSelector": "value",
    "count": true,
    "groupName": "value",
    "orderBy": "value",
    "pageNo": 1,
    "pageSize": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListCSMCIInstances --cli-profile=profileName --cli-jsonInput=request.json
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
      "class_Id": 1194,
      "class_Name": "SYS_DataCenter",
      "id": "C726DF8E2E8446FDA17D6D3B7C495DFF",
      "last_Modified": 1496321202457,
      "name": "shanghai",
      "remark": "Upload device From IES",
      "resId": "C726DF8E2E8446FDA17D6D3B7C495DFF"
    }
  ],
  "pageSize": 20,
  "totalNum": 1,
  "totalPageNo": 1
}
```

## Common Error Codes

No built-in error code data for this service.
