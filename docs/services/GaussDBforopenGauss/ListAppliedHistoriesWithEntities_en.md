# ListAppliedHistoriesWithEntities

This API is used to view application records of a parameter template.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v4/{{project_id}}/configurations/{{config_id}}/applied-histories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --config_id
    required    string    path    **Definition**:
    Parameter template ID.  Obtain the parameter template ID by referring to [Obtaining Parameter Templates](#EN-US_TOPIC_0000001977546618).
    **Constraints**:
    N/A
    **Range**:
    The value can contain 36 characters. Only letters and digits are allowed.
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query. For example, if this parameter is set to 10, a maximum of 10 records can be displayed.
    **Constraints**:
    N/A
    **Range**:
    [1, 100]
    **Default Value**:
    100
  --offset
    optional    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter. For example, if this parameter is set to 0 and limit is set to 10, only the 1st to 10th data records are displayed.
    **Constraints**:
    N/A
    **Range**:
    [0,2147483647]
    **Default Value**:
    0: The query starts from the first data record.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListAppliedHistoriesWithEntities --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListAppliedHistoriesWithEntities --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "config_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListAppliedHistoriesWithEntities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Definition**:
    Total number of instances.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  histories.[N].instance_id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  histories.[N].instance_name
    string    **Definition**:
    Instance name in the current region.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  histories.[N].apply_result
    string    **Definition**:
    Application result.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  histories.[N].applied_at
    string    **Definition**:
    Time when the EIP is bound or unbound. The format is yyyy-mm-ddThh:mm:ssZ.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  histories.[N].error_code
    string    **Definition**:
    Error code.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "histories": [
    {
      "applied_at": "2022-08-09T03:06:52+0800",
      "apply_result": "SUCCESS",
      "error_code": null,
      "instance_id": "f8a515ee3dd5491294878af46e435f62in14",
      "instance_name": "gaussha-lyj"
    },
    {
      "applied_at": "2022-08-09T03:06:52+0800",
      "apply_result": "FAILED",
      "error_code": "DBS.280005",
      "instance_id": "9f9d4f3ae3b2440cb9dbe3a48382dc47in06",
      "instance_name": "please-del-it"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
