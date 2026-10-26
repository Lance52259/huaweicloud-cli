# SetRedistributionPriority

Update redistribution table priorities.

- Service: DWS (DWS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/clusters/{{cluster_id}}/redistribution/priority`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Parameter Description**:
    Cluster ID. For details, see [Obtaining a Cluster ID](dws_02_00068.xml).
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --db_name
    optional    string    body    **Parameter Description**:
    Database name.
    **Constraints**:
    N/A.
    **Value Range**:
    1~1024
    **Default Value**:
    N/A.
  --priority.[N].id
    optional    integer    body    **Parameter Description**:
    Table ID.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --priority.[N].redis_order
    optional    integer    body    **Parameter Description**:
    Priority.
    **Constraints**:
    N/A.
    **Value Range**:
    1~1024
    **Default Value**:
    N/A.
  --priority.[N].schema_name
    optional    string    body    **Parameter Description**:
    Mode name.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --priority.[N].table_name
    optional    string    body    **Parameter Description**:
    Table name.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS SetRedistributionPriority --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS SetRedistributionPriority --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "db_name": "value",
    "priority": [
      {
        "id": 1,
        "redis_order": 1,
        "schema_name": "value",
        "table_name": "value"
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS SetRedistributionPriority --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    object    Empty response for successful requests.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
