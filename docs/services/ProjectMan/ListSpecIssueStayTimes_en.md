# ListSpecIssueStayTimes

Obtains the dwell time of a specified work item.

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `POST /v4/issues/duration`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --issue_ids.[N]
    optional    array<string>    body    Identifies a work item.
  --project_id
    optional    string    body    project uuid
```

## Examples

1. Run `hcloud ProjectMan ListSpecIssueStayTimes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan ListSpecIssueStayTimes --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "issue_ids": [
      {}
    ],
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan ListSpecIssueStayTimes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  fails.[N]
    array<string>    Identifies a work item
  data.[N].id
    string    Work Item ID
  data.[N].stay_time
    integer    Dwelling time (unit: second)
  total_stay_time
    integer    Sum of dwell time (unit: second)
  total
    integer    Number of work items summed up by dwell time
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n\t\"fails\": [\n\t\t\"1212123\"\n\t],\n\t\"data\": [\n\t\t{\n\t\t\t\"id\": \"6330741\",\n\t\t\t\"stay_time\": 1238172\n\t\t}\n\t],\n\t\"total_stay_time\": 1238172,\n\t\"total\": 1\n}"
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
