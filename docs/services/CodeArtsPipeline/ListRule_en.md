# ListRule

List Rule

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/rules/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --limit
    required    integer    query    Number of entries per page.
  --offset
    required    integer    query    Indicates the offset from which the query starts. The value of offset is greater than or equal to 0.
  --cloud_project_id
    optional    string    query    Project ID
  --name
    optional    string    query    Rule name, which is used for fuzzy query.
  --type
    optional    string    query    Rule Type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline ListRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "cloud_project_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline ListRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "id": "425eba0deaf04596a74cf7967d7fc04d",
      "name": "CreateRule-20230919104204",
      "operate_time": 1695091381000,
      "operator": "SectestB",
      "type": "Test",
      "version": "07ef68721822485dba6c326829567095"
    },
    {
      "id": "35a14c7a215745999cd579cfd862982e",
      "name": "0919-0919",
      "operate_time": 1695091297000,
      "operator": "SectestB",
      "type": "Gate",
      "version": "318e271a3fb24a888d5f484244ee994d"
    },
    {
      "id": "fddb790b7b024c6aa8d53e50577b1464",
      "name": "CreateRule0919",
      "operate_time": 1695091251000,
      "operator": "SectestB",
      "type": "Gate",
      "version": "185537e4a10e418ba5f8ad424fabbb7e"
    },
    {
      "id": "062f3ca8f9b14eb79af09069a227fc8c",
      "name": "CreateRuleiam",
      "operate_time": 1695072045000,
      "operator": "testqxy",
      "type": "Gate",
      "version": "c12fb9341230457890993533e03ab374"
    },
    {
      "id": "b3def7ae86d844718de5eb248c1271d3",
      "name": "CreateRuleiam0023",
      "operate_time": 1694682961000,
      "operator": "SectestB",
      "type": "Gate",
      "version": "58a0ee7673924a1dadcf6ec28d23864c"
    },
    {
      "id": "ce74e818321d4d40b5235c0309fd8cda",
      "name": "apitest-create-1694588962601-QsaY",
      "operate_time": 1694588963000,
      "operator": "devcloud_xxxx",
      "type": "Gate",
      "version": "d65df316e067454db9467736412db418"
    },
    {
      "id": "22973b3a02fe439ea8b642b3a6e23e02",
      "name": "CodeCheck",
      "operate_time": 1694500871000,
      "operator": "testjyw",
      "type": "Gate",
      "version": "14cb09a530c744418013cf254e7dd262"
    },
    {
      "id": "a440107f12ea40439abf7203c0b3c264",
      "name": "CreateRule-20230912144025",
      "operate_time": 1694500845000,
      "operator": "testjyw",
      "type": "Build",
      "version": "1e99dbd87183453e9c719ded49cd3f9d"
    },
    {
      "id": "590700d339d44fb9beee87366332509b",
      "name": "CreateRule-20230912140536",
      "operate_time": 1694498754000,
      "operator": "devcloud_xxxx",
      "type": "Gate",
      "version": "a35c74fc13ea4cdfa32ca541b3b92b2d"
    },
    {
      "id": "defe9a17d6ae468cb7224b080fe418a3",
      "name": "CreateRule-20230911100734-chq",
      "operate_time": 1694398087000,
      "operator": "devcloud_xxxx",
      "type": "Gate",
      "version": "dbd00db8d87747fda87eb0b9a0a4d3ac"
    }
  ],
  "total": 379
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
