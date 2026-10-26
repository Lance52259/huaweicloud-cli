# ListRedistributionSchema

Obtain the schema information of tables to be redistributed.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/redistribution/schemas`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Parameter Description**:
    Cluster ID. For details, see [Obtaining a Cluster ID](dws_02_00068.xml).
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --db_name
    required    string    query    **Parameter Description**:
    Pagination offset.
    **Constraints**:
    N/A.
    **Value Range**:
    ^[a-zA-Z0-9\u4e00-\u9fa5_.+= :@!#-]{0,255}$
    **Default Value**:
    null
  --limit
    optional    integer    query    **Parameter Description**:
    Pagination count.
    **Constraints**:
    N/A.
    **Value Range**:
    Valid value: greater than or equal to 1.
    **Default Value**:
    10
  --offset
    optional    integer    query    **Parameter Description**:
    Pagination offset, starting from 0, page number minus 1.
    **Constraints**:
    N/A.
    **Value Range**:
    Valid value: greater than or equal to 0.
    **Default Value**:
    0
  --schema_name
    optional    string    query    **Parameter Description**:
    Schema name.
    **Constraints**:
    N/A.
    **Value Range**:
    ^[a-zA-Z0-9\u4e00-\u9fa5_.+= ,:@!#-]{0,2048}$
    **Default Value**:
    null
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS ListRedistributionSchema --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ListRedistributionSchema --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "limit": 1,
    "offset": 1,
    "schema_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS ListRedistributionSchema --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    **Parameter Description**:
    Error code.
    **Value Range**:
    Fixed value DWS.0000 when the request is normal.
  error_msg
    string    **Parameter Description**:
    Error message.
    **Value Range**:
    N/A.
  schemas.[N].schema_name
    string    **Parameter Description**:
    Schema name.
    **Value Range**:
    N/A.
  schemas.[N].redis_order
    integer    **Parameter Description**:
    Priority number.
    **Value Range**:
    Integer greater than 0
  count
    integer    **Parameter Description**:
    Total data count.
    **Value Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "error_code": "DWS.0000",
  "error_msg": "Request processed successfully!",
  "schemas": [
    {
      "redis_order": 1024,
      "schema_name": "scheduler"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
