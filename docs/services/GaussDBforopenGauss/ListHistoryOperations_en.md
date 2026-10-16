# ListHistoryOperations

This API is used to query the change history of a parameter template.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations/{{config_id}}/histories`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud GaussDBforopenGauss ListHistoryOperations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListHistoryOperations --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud GaussDBforopenGauss ListHistoryOperations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  histories.[N].parameter_name
    string    **Definition**:
    Parameter name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  histories.[N].old_value
    string    **Definition**:
    Original parameter value.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  histories.[N].new_value
    string    **Definition**:
    Modified parameter value.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  histories.[N].update_result
    string    **Definition**:
    Update result.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  histories.[N].updated_at
    string    **Definition**:
    Update time, in UTC format. For example, 2018-05-28T02:21:36Z.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  total_count
    integer    **Definition**:
    Total number of instances.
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
      "new_value": "12298",
      "old_value": "12295",
      "parameter_name": "audit_system_object",
      "update_result": "SUCCESS",
      "updated_at": "2022-08-09T03:06:52+0800"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
