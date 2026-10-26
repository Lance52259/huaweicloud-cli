# CreateCollectConfig

This API is used to save cloud service collection configurations.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/collector/cloudlogs/config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region_id
    optional    string    query    Region ID.
  --config.[N].csvc_display
    required    string    body    Cloud service description.
  --config.[N].enable
    required    integer    body    Status. **0**: disabled; **1**: enabled.
  --config.[N].shards
    required    integer    body    Number of required partitions.
  --config.[N].source_display
    required    string    body    Data source description.
  --config.[N].source_id
    required    integer    body    Data source ID.
  --config.[N].ttl
    required    integer    body    Data lifecycle.
  --dataspace_id
    required    string    body    Data space ID.
  --dataspace_name
    required    string    body    Data space name.
  --workspace_id
    required    string    body    Workspace ID.
  --config.[N].accounts.[N]
    optional    array<string>    body    Managed account list. This parameter is not required in non-cross-account scenarios.
  --config.[N].action
    optional    string    body    Operation
  --config.[N].alert
    optional    boolean    body    Auto alert conversion.
  --config.[N].all_accounts
    optional    boolean    body    Whether to access all managed accounts.
  --config.[N].csvc
    optional    string    body    Cloud product.
  --config.[N].new_account_auto_access
    optional    boolean    body    Whether to automatically synchronize new accounts.
  --config.[N].source_name
    optional    string    body    Log name.
  --domain_id
    optional    string    body    Account ID.
  --lts_config.[N].config_name
    optional    string    body    Configuration name.
  --lts_config.[N].description
    optional    string    body    Description.
  --lts_config.[N].enable
    optional    string    body    Whether to enable.
  --lts_config.[N].log_group_id
    optional    string    body    Log ID.
  --lts_config.[N].log_stream_id
    optional    string    body    Log stream ID.
  --lts_config.[N].log_type
    optional    string    body    Log type.
  --lts_config.[N].log_type_prefix
    optional    string    body    Log prefix.
  --lts_config.[N].pipe_alias
    optional    string    body    Log alias.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateCollectConfig/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateCollectConfig/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "config": [
      {
        "accounts": [
          {}
        ],
        "action": "value",
        "alert": true,
        "all_accounts": true,
        "csvc": "value",
        "csvc_display": "value",
        "enable": 1,
        "new_account_auto_access": true,
        "shards": 1,
        "source_display": "value",
        "source_id": 1,
        "source_name": "value",
        "ttl": 1
      }
    ],
    "dataspace_id": "value",
    "dataspace_name": "value",
    "domain_id": "value",
    "lts_config": [
      {
        "config_name": "value",
        "description": "value",
        "enable": "value",
        "log_group_id": "value",
        "log_stream_id": "value",
        "log_type": "value",
        "log_type_prefix": "value",
        "pipe_alias": "value"
      }
    ],
    "workspace_id": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "region_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreateCollectConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].alert
    boolean    Auto alert conversion.
  [N].allow_alert
    boolean    Whether to enable auto alert conversion.
  [N].allow_lts
    boolean    Whether to allow long-term storage.
  [N].csvc_display
    string    Cloud service description.
  [N].datasets.[N].csvc
    string    Cloud service to which the data source belongs. For example, enter **hss** for server security.
  [N].datasets.[N].enable
    string    Status. **0**: disabled; **1**: enabled.
  [N].datasets.[N].is_region
    integer    Location information. **1**: region; **0**: global.
  [N].datasets.[N].reference.csvc_display
    string    Cloud service description.
  [N].datasets.[N].reference.source_display
    string    Data source description.
  [N].datasets.[N].reference.link
    string    URL.
  [N].datasets.[N].reference.csvc_help
    string    Cloud service help.
  [N].datasets.[N].reference.source_help
    string    Data source help.
  [N].datasets.[N].source_id
    integer    Data source ID.
  [N].datasets.[N].source_name
    string    Data source name.
  [N].datasets.[N].target
    object    Destination pipeline information.
  [N].datasets.[N].type
    integer    Subscription type. **1**: tenant subscription; **2**: tenant industry monitoring subscription; **3**: platform industry monitoring subscription. Currently, the value is 1.
  [N].region
    boolean    Whether to collect data by region.
  [N].source_display
    string    Data source description.
  [N].success
    boolean    Whether the creation is successful.
  [N].total
    integer    Number of collected logs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "alert": false,
    "allow_alert": false,
    "allow_lts": false,
    "csvc_display": "Cloud Trace Service (CTS)",
    "datasets": [],
    "region": false,
    "source_display": "CTS logs",
    "success": true,
    "total": 0
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
