# ShowApplyHistory

Viewing Application Records of a Parameter Template

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations/{{config_id}}/applied-histories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --config_id
    required    string    path    **Explanation**
    Parameter group ID
    **Constraints**
    N/A
    **Values**
    N/A
    **Default value**
    N/A
  --limit
    optional    integer    query    **Explanation**
    Maximum records to be queried
    **Constraints**
    N/A
    **Values**
    1 to 100
    **Default value**
    If this parameter is not transferred, the first 100 records are queried by default.
  --offset
    optional    integer    query    **Explanation**
    Index offset
    **Constraints**
    N/A
    **Values**
    The value must be a non-negative number.
    **Default value**
    If offset is set to N, the query starts from the N+1 piece of data. The default value is 0, which indicates that the query starts from the first piece of data.
```

## Examples

```bash
hcloud GaussDBforNoSQL ShowApplyHistory --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  histories.[N].applied_at
    string    **Explanation**
    Effective time in the yyyy-MM-ddTHH:mm:ssZ format.
    **Values**
    T is the separator between calendar and hourly notation of time. Z indicates the time zone offset.
  histories.[N].apply_result
    string    **Explanation**
    Application result
    **Values**
    - SUCCESS: indicates that the parameter template is applied to the corresponding instance.
    - APPLYING: indicates that the parameter template is being applied to the corresponding instance.
    - FAILED: indicates that the parameter template fails to be applied to the corresponding instance.
  histories.[N].failure_reason
    string    **Explanation**
    Failure cause
    **Values**
    N/A
  histories.[N].instance_id
    string    **Explanation**
    Instance ID
    **Values**
    N/A
  histories.[N].instance_name
    string    **Explanation**
    Instance name
    **Values**
    N/A
  total_count
    integer    **Explanation**
    Total number of records
    **Values**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "histories": {
    "applied_at": "2022-07-20T03:46:44.792Z",
    "apply_result": "SUCCESS",
    "instance_id": "a2d0cf32db3e4f2aa3a684240e10b457in06",
    "instance_name": "nosql-4525-fqy"
  },
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
