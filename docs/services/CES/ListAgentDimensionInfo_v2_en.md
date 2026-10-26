# ListAgentDimensionInfo

This API is used to query the original dimension value based on the ECS/BMS resource ID and special dimension value for disks, mount points, processes, GPUs, and RAID controllers. This API is not required for other dimensions.

- Service: CES (CES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/agent-dimensions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Resource ID, for example, **4270ff17-aba3-4138-89fa-820594c39755**.
    **Constraints**
    N/A
    **Range**
    36 characters.
    **Default Value**
    N/A
  --dim_name
    required    string    query    **Definition**
    Dimension name.
    **Constraints**
    N/A
    **Range**
    Enumerated values. The value can be **mount_point**, **disk**, **proc**, **gpu**, or **raid**.
    **Default Value**
    N/A
  --dim_value
    optional    string    query    **Definition**
    Dimension value. Under the same **instance_id**, the same **dim_value** * corresponds to the same original dimension value **origin_value**, so you do not need to call this API for multiple times. You are advised to combine **instance_id** and **dim_value** as the key for data cache and reuse.
    **Constraints**
    N/A
    **Range**
    The value must contain 32 characters, for example, **2e84018fc8b4484b94e89aae212fe615**.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    1 to 1,000.
    **Default Value**
    1000
  --offset
    optional    integer    query    **Definition**
    Pagination offset.
    **Constraints**
    N/A
    **Range**
    0 to 2,147,483,647.
    **Default Value**
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES ListAgentDimensionInfo/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ListAgentDimensionInfo/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "dim_name": "value",
    "dim_value": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ListAgentDimensionInfo/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  dimensions.[N].name
    string    **Definition**:
    Dimension name.
    **Value range**:
    Enumerated values. The value can be **mount_point**, **disk**, **proc**, **gpu**, or **raid**.
  dimensions.[N].value
    string    **Definition**:
    Dimension value.
    **Value range**:
    The value can contain 32 characters.
  dimensions.[N].origin_value
    string    **Definition**:
    Actual dimension information.
    **Range**
    The value can contain 1 to 1,024 characters.
  count
    integer    **Definition**:
    Total number of dimensions.
    **Value range**:
    The value is an integer from **0** to **2147483647**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 10,
  "dimensions": [
    {
      "name": "disk",
      "origin_value": "vda",
      "value": "2e84018fc8b4484b94e89aae212fe615"
    },
    {
      "name": "disk",
      "origin_value": "vdc",
      "value": "6a1b2de69eeb9a037ea23de6b529394d"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
