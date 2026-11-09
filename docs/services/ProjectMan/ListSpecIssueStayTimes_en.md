# ListSpecIssueStayTimes

Obtains the dwell time of a specified work item.

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `POST /v4/issues/duration`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --issue_ids.[N]
    optional    array<string>    body    Identifies a work item.
  --project_id
    optional    string    body    project uuid
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ProjectMan ListSpecIssueStayTimes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan ListSpecIssueStayTimes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "issue_ids": [
      {}
    ],
    "project_id": "41bd3eab86544863b8fc92ffcd35e3c8"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ProjectMan ListSpecIssueStayTimes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
