# ListInstanceGroup

Querying Instance Group List

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/batch-inspection/instance-group`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --datastore_type
    required    string    query    Datastore type. MySQL, TaurusDB, GaussDB, and MariaDB are supported.
  --group_name
    optional    string    query    Instance Group Name
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListInstanceGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListInstanceGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "group_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListInstanceGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    total
  instance_group_list.[N].group_id
    integer    Instance Group ID
  instance_group_list.[N].group_name
    string    Instance Group Name
  instance_group_list.[N].description
    string    Description
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "check_result": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
