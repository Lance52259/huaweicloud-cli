# ListParamsTemplateApplyHistory

This API is used to query application records of a parameter template.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations/{{config_id}}/apply-history`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --config_id
    required    string    path    Parameter template ID.
  --limit
    optional    integer    query    Number of records to be queried. The default value is **10**. The value must be a positive integer ranging from 1 to 100.
  --offset
    optional    integer    query    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The value is **0** by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

```bash
hcloud GaussDB ListParamsTemplateApplyHistory --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Number of application records.
  histories.[N].target_id
    string    ID of the instance that the template is applied to.
  histories.[N].target_name
    string    Name of the instance that the template is applied to.
  histories.[N].apply_result
    string    Application results.
  histories.[N].applied_at
    number    Time when the template was applied.
  histories.[N].error_code
    string    Error code.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "histories": [
    {
      "appliedAt": 1712246191000,
      "applyResult": "SUCCESS",
      "errorCode": "",
      "targetId": "06789bdfbe414d78b9cef1b79d7d9680in07",
      "targetName": "gauss-11"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
