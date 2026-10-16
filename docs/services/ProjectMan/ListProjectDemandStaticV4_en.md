# ListProjectDemandStaticV4

Obtaining Requirement Statistics

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/demand-statistic`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ProjectMan ListProjectDemandStaticV4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  demand_statistics.[N].closed_num
    integer    Closed Qty.
  demand_statistics.[N].module
    string    Module
  demand_statistics.[N].new_num
    integer    Number of new sites.
  demand_statistics.[N].process_num
    integer    Quantity in Development
  demand_statistics.[N].rejected_num
    integer    Rejected Qty.
  demand_statistics.[N].solved_num
    integer    Resolved Issues
  demand_statistics.[N].test_num
    integer    Quantity in the Test
  demand_statistics.[N].total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "demand_statistics": [
    {
      "closed_num": 1,
      "module": "Charging",
      "new_num": 1,
      "process_num": 1,
      "rejected_num": 1,
      "solved_num": 1,
      "test_num": 1,
      "total": 1
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
