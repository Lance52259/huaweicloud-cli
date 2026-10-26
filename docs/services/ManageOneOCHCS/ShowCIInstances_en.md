# ShowCIInstances

Query the data of a specified CI instance.

**Interface SLA:**

|SLA|Definition|
|-----|-----|
|Request success rate| ≥ 99.9%|
|Availability|Tier 1|
|Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
|Throughput|30 times/minute|
|TP50 request latency|1000 ms|
|TP99.9 request latency|2000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/tenant-resource/v1/instances/{{class-name}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --condition
    optional    string    header    Query conditions, subject to the HttpHeader maximum character limit of 16,384. Condition example: [{"simple":{"name":"regionId","value":"C4CA4238A0B933828DCC509A6F75849B","operator":"equal"}},{"logOp":"and","simple":{"caseSensitive":false,"name":"name","value":"NGINX-0","operator":"equal"}}]. Field Description: Condition (keyword), Simple (keyword), logOp (conditional connector, possible values ​​include "and" and "or"), name (resource attribute name), value (attribute value), operator (possible values ​​include "equal", "not equal", "contain", "not contain", "in", "not in", "is null", "not null", etc.). Condition Description: {"simple":{"name":"regionId","value":"C4CA4238A0B933828DCC509A6F75849B","operator":"equal"}} indicates that regionId="C4CA4238A0B933828DCC509A6F75849B". {"logOp":"and","simple":{"caseSensitive":false,"name":"name","value":"NGINX-0","operator":"equal"}} indicates that name="NGINX-0". Adding "caseSensitive":false indicates that the attribute value "NGINX-0" is case-insensitive. "logOp":"and" indicates that this query condition is in an AND relationship with the previous condition.
  --contentSelector
    optional    string    header    Indicates the to-be-returned field. By default, all fields are returned in the ["attr1","attr2"] format.
  --count
    optional    boolean    header    -
  --orderBy
    optional    string    header    Indicates the sequencing method. The format is [{"field":"attr1","asc":true}].When data is queried by page, you are advised to set this parameter to determine the sorting field and order to ensure that the data is returned in sequence.
  --pageNo
    optional    integer    header    Indicates the page number. The default value is 1. If the value is less than 1, the default value is used.
  --pageSize
    optional    integer    header    Indicates the page size. The default value is 20. If the value is less than 1, the default value is used.
  --class-name
    required    string    path    Indicates the name of a resource class. The value is selected from resource types provided in  *Resources* *Northbound* *Model*.
  --cloudId
    optional    string    query    Indicates the instance cloudId. Set it to the same value as **cloudId** in the response parameters in "Querying the Data of a Specified CI Instance".
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowCIInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowCIInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "class-name": "value"
  },
  "query": {
    "cloudId": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowCIInstances --cli-profile=profileName --cli-jsonInput=request.json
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
      "arch": "",
      "bizRegionId": "",
      "bizRegionName": "",
      "class_Id": 1045,
      "class_Name": "CLOUD_IMAGE",
      "createdAt": "2017-04-17T08:04:50Z",
      "id": 582467356328447200,
      "imageSize": "18",
      "last_Modified": 1492420491805,
      "minDisk": "0",
      "minRam": "0",
      "name": "testCreateImageByECS_kvm",
      "nativeId": "ac28c940-eb87-43d0-82fa-7f8e1a0ffd92",
      "osType": "Linux",
      "osVersion": "Ubuntu 10.04 64bit",
      "ownerId": 5924528924539079000,
      "projectId": "9f36d1f0dfc247aa925ec1b35856ff8f",
      "regionId": 1,
      "regionName": "Global",
      "resId": 5249518643927268000,
      "tenantId": "",
      "tenantName": ""
    }
  ],
  "pageSize": 1,
  "totalNum": 48,
  "totalPageNo": 48
}
```

## Common Error Codes

No built-in error code data for this service.
