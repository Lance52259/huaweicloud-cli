# CreateCollectConfig

This API is used to save cloud service collection configurations.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `POST /v2/{{project_id}}/collector/cloudlogs/config`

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

Run `hcloud SecMaster CreateCollectConfig/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateCollectConfig/v2 --skeleton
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
        "action": "**CREATE**: create; **DELETE**: delete; and **ALL**: all data",
        "alert": true,
        "all_accounts": true,
        "csvc": "hss",
        "csvc_display": "Server security.",
        "enable": 1,
        "new_account_auto_access": true,
        "shards": 2,
        "source_display": "HSS alarms.",
        "source_id": 27,
        "source_name": "HSS alarms.",
        "ttl": 180
      }
    ],
    "dataspace_id": "a00106ba-bede-453c-8488-b60c70bd6aed",
    "dataspace_name": "cloudlogs_2b31ed520xxxxxxebedb6e57xxxxxxxx",
    "domain_id": "0531ed520xxxxxxebedb6e57xxxxxxxx,0531ed520xxxxxxebedb6e57xxxxxxxx",
    "lts_config": [
      {
        "config_name": "Configuration.",
        "description": "Description.",
        "enable": "ACTIVE",
        "log_group_id": "dd723a1e-43b4-4964-943c-e43fd1d1bef3",
        "log_stream_id": "dd723a1e-43b4-4964-943c-e43fd1d1bef3",
        "log_type": "apig",
        "log_type_prefix": "lts_secsm_",
        "pipe_alias": "Pipeline alias."
      }
    ],
    "workspace_id": "c22106ba-bede-453c-8488-b60c70bd6aed"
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
hcloud SecMaster CreateCollectConfig/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  alert
    boolean    Auto alert conversion.
  allow_alert
    boolean    Whether to enable auto alert conversion.
  allow_lts
    boolean    Whether LTS is supported.
  csvc_display
    string    Cloud service description.
  region
    string    Region.
  source_display
    string    Data source description.
  success
    boolean    Whether the creation is successful.
  total
    integer    Number of records.
  datasets.[N].csvc
    string    Cloud service to which the data source belongs. For example, enter **hss** for server security.
  datasets.[N].enable
    string    Status. **0**: disabled; **1**: enabled.
  datasets.[N].is_region
    integer    Location information. **1**: region; **0**: global.
  datasets.[N].reference.csvc_display
    string    Cloud service description.
  datasets.[N].reference.source_display
    string    Data source description.
  datasets.[N].reference.link
    string    URL.
  datasets.[N].reference.csvc_help
    string    Cloud service help.
  datasets.[N].reference.source_help
    string    Data source help.
  datasets.[N].source_id
    integer    Data source ID.
  datasets.[N].source_name
    string    Data source name.
  datasets.[N].target
    object    Destination pipeline information.
  datasets.[N].type
    integer    Subscription type. **1**: tenant subscription; **2**: tenant industry monitoring subscription; **3**: platform industry monitoring subscription. Currently, the value is 1.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alert": true,
  "allow_alert": true,
  "allow_lts": false,
  "csvc_display": "Server security.",
  "datasets": [
    {
      "csvc": "hss",
      "enable": 1,
      "is_region": 0,
      "reference": {
        "csvc_display": "Server security.",
        "csvc_help": "xxxxx",
        "link": "cloud.com/xxx",
        "source_display": "HSS alarms.",
        "source_help": "xxxxx"
      },
      "source_id": 27,
      "source_name": "hss_alarm",
      "target": {},
      "type": 1
    }
  ],
  "region": false,
  "source_display": "HSS alarms.",
  "success": true,
  "total": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
