# ShrinkCn

This API is used to delete coordinator nodes (CNs).

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/instances/{{instance_id}}/coordinators`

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
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --node_id_list.[N]
    required    array<string>    body    **Definition**：
    IDs of nodes to be deleted.
    **Constraints**：
    N/A
```

## Examples

1. Run `hcloud GaussDBforopenGauss ShrinkCn --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ShrinkCn --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "node_id_list": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ShrinkCn --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition**：
    ID of the job for changing an instance name.
    **Range**：
    N/A
  order_id
    string    **Definition**：
    Order ID. This parameter is returned only when your instance is billed at a yearly/monthly basis. No information is returned when you unsubscribe from a yearly/monthly instance that has expired.
    **Range**：
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "e96bbb23-e053-4bd0-b0b7-16ad3f5d9b6d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
