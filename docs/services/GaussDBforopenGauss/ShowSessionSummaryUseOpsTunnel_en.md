# ShowSessionSummaryUseOpsTunnel

This API is used to query session summary information.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/session/statistic/session-summary`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --use_ops_tunnel
    required    boolean    query    **Definition**:
    Whether to use the emergency channel.
    **Constraints**:
    N/A
    **Range**:
    - true: Use the emergency channel.
    - false: Do not use the emergency channel.
    
    **Default Value**:
    false
  --component_id
    optional    string    query    **Definition**:
    Component ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --node_id
    optional    string    query    **Definition**:
    Node ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ShowSessionSummaryUseOpsTunnel --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ShowSessionSummaryUseOpsTunnel --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "component_id": "value",
    "node_id": "value",
    "use_ops_tunnel": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ShowSessionSummaryUseOpsTunnel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  active_count
    integer    **Definition**:
    Number of active sessions.
    **Range**:
    N/A
  total_count
    integer    **Definition**:
    Total number of sessions.
    **Range**:
    N/A
  max_query_time_cost
    integer    **Definition**:
    Maximum SQL execution time, in seconds.
    **Range**:
    N/A
  max_transaction_time_cost
    integer    **Definition**:
    Maximum transaction execution time, in seconds.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "active_count": 55,
  "max_query_time_cost": 10,
  "max_transaction_time_cost": 2,
  "total_count": 100
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
