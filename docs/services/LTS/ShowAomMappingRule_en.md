# ShowAomMappingRule

This interface is used to query the access lts of a single AOM log.

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/lts/aom-mapping/{{rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --rule_id
    required    string    path    Access Rule ID
```

## Examples

```bash
hcloud LTS ShowAomMappingRule --cli-profile=profileName --project_id=value --rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  "error_code": "SVCSTG.ALS.200203",
  "error_msg": "add or update exception"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "LTS.0414",
  "error_msg": "Invalid token"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "LTS.0003",
  "error_msg": "parse_token_failed"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
