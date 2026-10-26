# CreateAomMappingRules

This interface is used to create an AOM log access lts rule.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/lts/aom-mapping`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --isBatch
    required    boolean    query    Indicates whether to enable automatic mapping.
  --project_id
    required    string    body    project ID
  --rule_info.cluster_id
    required    string    body    Cluster ID
  --rule_info.cluster_name
    required    string    body    Cluster name
  --rule_info.deployments.[N]
    required    array<string>    body    workload
  --rule_info.files.[N].file_name
    required    string    body    path name
  --rule_info.files.[N].log_stream_info.target_log_group_id
    required    string    body    Log group ID
  --rule_info.files.[N].log_stream_info.target_log_group_name
    required    string    body    Name of the target log group.
  --rule_info.files.[N].log_stream_info.target_log_stream_id
    required    string    body    Log stream ID
  --rule_info.files.[N].log_stream_info.target_log_stream_name
    required    string    body    Name of the target log group.
  --rule_info.namespace
    required    string    body    name space
  --rule_name
    required    string    body    Access Rule Name
  --rule_id
    optional    string    body    Access Rule ID
  --rule_info.container_name
    optional    string    body    Container Name
  --rule_info.deployments_prefix
    optional    string    body    Log Stream Prefix
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS CreateAomMappingRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS CreateAomMappingRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "project_id": "value",
    "rule_id": "value",
    "rule_info": {
      "cluster_id": "value",
      "cluster_name": "value",
      "container_name": "value",
      "deployments": [
        {}
      ],
      "deployments_prefix": "value",
      "files": [
        {
          "file_name": "value",
          "log_stream_info": {
            "target_log_group_id": "value",
            "target_log_group_name": "value",
            "target_log_stream_id": "value",
            "target_log_stream_name": "value"
          }
        }
      ],
      "namespace": "value"
    },
    "rule_name": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "isBatch": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS CreateAomMappingRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  project_id
    string    project ID
  rule_id
    string    Access Rule ID
  rule_info
    object    Access Rule Details
  rule_info.cluster_id
    string    Cluster ID
  rule_info.cluster_name
    string    Cluster name
  rule_info.container_name
    string    Container Name
  rule_info.deployments
    array    workload
  rule_info.deployments_prefix
    string    Log Stream Prefix
  rule_info.files
    array    Access Rule Details
  rule_info.files.file_name
    string    path name
  rule_info.files.log_stream_info
    object    Access Rule Details
  rule_info.files.log_stream_info.target_log_group_id
    string    Log group ID
  rule_info.files.log_stream_info.target_log_group_name
    string    Name of the target log group.
  rule_info.files.log_stream_info.target_log_stream_id
    string    Log stream ID
  rule_info.files.log_stream_info.target_log_stream_name
    string    Name of the target log group.
  rule_info.namespace
    string    name space
  rule_name
    string    Access Rule Name
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "project_id": "string",
    "rule_id": "string",
    "rule_info": {
      "cluster_id": "string",
      "cluster_name": "string",
      "container_name": "string",
      "deployments": [
        "string"
      ],
      "deployments_prefix": "string",
      "files": [
        {
          "file_name": "string",
          "log_stream_info": {
            "target_log_group_id": "string",
            "target_log_group_name": "string",
            "target_log_stream_id": "string",
            "target_log_stream_name": "string"
          }
        }
      ],
      "namespace": "string"
    },
    "rule_name": "string"
  }
]
```
### Error response example (HTTP 400)

```json
{
  "applications/json": {
    "error_code": "LTS.0742",
    "error_msg": "AOM mapping rule log group id does not exsit"
  }
}
```
### Error response example (HTTP 401)

```json
{
  "applications/json": {
    "error_code": "LTS.0414",
    "error_msg": "Invalid token"
  }
}
```
### Error response example (HTTP 403)

```json
{
  "applications/json": {
    "error_code": "LTS.0003",
    "error_msg": "parse_token_failed"
  }
}
```
### Error response example (HTTP 500)

```json
{
  "applications/json": {
    "error_code": "LTS.0202",
    "error_msg": "Failed to query lts struct log"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
