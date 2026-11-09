# ChangeTransactionSwitchStatus

Enables or disables the historical transaction function. Only the MySQL engine is supported, and the full SQL or slow SQL function must be enabled.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/transaction/switch`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type
  --instance_id
    required    string    path    Instance ID
  --datastore_type
    required    string    body    Database type. MySQL is supported.
  --switch_status
    required    string    body    Switch status
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ChangeTransactionSwitchStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ChangeTransactionSwitchStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "datastore_type": "MySQL",
    "switch_status": "Enabled"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ChangeTransactionSwitchStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  switch_status
    string    Switch status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "switch_status": "Enabled"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
