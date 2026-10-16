# ChangeGaussMySqlInstanceSpecification

This API is used to change DB instance specifications.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --resize_flavor.spec_code
    required    string    body    Specification code.
  --is_auto_pay
    optional    string    body    Whether the order will be automatically paid after the specifications of a yearly/monthly instance are changed.
    
    - **true** (default value): The order will be automatically paid.
    - **false**: The order will be manually paid.
```

## Examples

1. Run `hcloud GaussDB ChangeGaussMySqlInstanceSpecification --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ChangeGaussMySqlInstanceSpecification --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "is_auto_pay": "value",
    "resize_flavor": {
      "spec_code": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB ChangeGaussMySqlInstanceSpecification --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the task for changing instance specifications. This parameter is only returned for pay-per-use instances.
  order_id
    string    Order ID. This parameter is only returned for yearly/monthly instances.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
