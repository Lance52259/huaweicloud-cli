# UpdateTransactionSplitStatus

This API is used to enable or disable transaction splitting for a proxy instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/proxy/transaction-split`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --proxy_id_list.[N]
    required    array<string>    body    Database proxy list of the instance. Only one proxy instance is supported.
  --transaction_split
    required    string    body    Whether to enable or disable transaction splitting. Value: **ON** or **OFF**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB UpdateTransactionSplitStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateTransactionSplitStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "proxy_id_list": [
      {}
    ],
    "transaction_split": "value"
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
hcloud GaussDB UpdateTransactionSplitStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Workflow ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "11921bf5-f286-45ee-ab35-12a3d4084c57"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
