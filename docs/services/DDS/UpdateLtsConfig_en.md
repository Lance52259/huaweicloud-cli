# UpdateLtsConfig

Associate instance logs with LTS log streams. The background automatically uploads instance logs to the associated LTS log streams.
After the association is successful, certain fees will be generated. For details, see the pricing details of LTS.
The system creates a structured configuration for the selected log stream.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/logs/lts-configs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --lts_configs.[N].instance_id
    required    string    body    Specifies the instance ID, which can be obtained by calling the API for querying instances and details.  If you do not have an instance, you can call the API used for creating an instance.
  --lts_configs.[N].log_type
    required    string    body    LTS log type, which cannot be empty. The options are as follows:
    - audit_log
  --lts_configs.[N].lts_group_id
    required    string    body    LTS log group ID. You can use the LTS API to query all log groups of an account.
  --lts_configs.[N].lts_stream_id
    required    string    body    LTS log stream ID. You can use the LTS API to query all log streams in a specified log group.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS UpdateLtsConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS UpdateLtsConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "lts_configs": [
      {
        "instance_id": "520c58ba00a3497e97ce0b9604874dd6in02",
        "log_type": "audit_log",
        "lts_group_id": "ec6dc499-1a63-4229-a0c2-a2afa8bcfc95",
        "lts_stream_id": "cae69d2e-378b-41dd-b3c9-3ca1cd5335bc"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDS UpdateLtsConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
