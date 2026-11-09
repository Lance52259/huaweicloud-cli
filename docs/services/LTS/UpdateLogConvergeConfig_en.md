# UpdateLogConvergeConfig

Only administrators or delegated administrators can update aggregation configurations.

- Service: LTS (LTS)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/lts/log-converge-config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --management_account_id
    required    string    body    ID of the administrator or delegated administrator account.
  --management_project_id
    required    string    body    Project ID of the administrator or delegated administrator.
  --member_account_id
    required    string    body    Organization member account ID.
  --organization_id
    required    string    body    Organization ID.
  --create_time
    optional    integer    body    Creation time
  --id
    optional    string    body    ID
  --log_mapping_config.[N].log_stream_config.[N].source_log_stream_id
    optional    string    body    Source Log Stream ID
  --log_mapping_config.[N].log_stream_config.[N].target_log_stream_eps_id
    optional    string    body    EPS ID of the target log stream.
  --log_mapping_config.[N].log_stream_config.[N].target_log_stream_id
    optional    string    body    Target Log Stream ID
  --log_mapping_config.[N].log_stream_config.[N].target_log_stream_name
    optional    string    body    Target Log Stream Name
  --log_mapping_config.[N].log_stream_config.[N].target_log_stream_ttl
    optional    integer    body    Target log stream ttl
  --log_mapping_config.[N].source_log_group_id
    optional    string    body    Source log group ID.
  --log_mapping_config.[N].target_log_group_id
    optional    string    body    ID of the target log group.
  --log_mapping_config.[N].target_log_group_name
    optional    string    body    Name of the target log group
  --member_project_id
    optional    string    body    Project ID of an organization member.
  --status
    optional    string    body    Status
  --update_time
    optional    integer    body    Update Time
  --version
    optional    string    body    Version
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS UpdateLogConvergeConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS UpdateLogConvergeConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "create_time": 1,
    "id": "value",
    "log_mapping_config": [
      {
        "log_stream_config": [
          {
            "source_log_stream_id": "value",
            "target_log_stream_eps_id": "value",
            "target_log_stream_id": "value",
            "target_log_stream_name": "value",
            "target_log_stream_ttl": 1
          }
        ],
        "source_log_group_id": "value",
        "target_log_group_id": "value",
        "target_log_group_name": "value"
      }
    ],
    "management_account_id": "37171f0867224cd59ecbeeb7deb8478c",
    "management_project_id": "39f98c6849d94b9285e5d75052d60b74",
    "member_account_id": "72a6744a41a848ed8bd045a7b6dedc78",
    "member_project_id": "value",
    "organization_id": "o-bibl3pen3vuazdnnj6tdyirnzs3n9bs4",
    "status": "value",
    "update_time": 1,
    "version": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS UpdateLogConvergeConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "creating"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
