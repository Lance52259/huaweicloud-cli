# BatchDeleteShards

Deleting Shards

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/shards/batch-delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition:**
    Instance ID, which can be obtained by calling the API described in Querying Instances and Details. If you do not have an instance, call the API described in Creating a DB Instance to create one.
    **Constraints:**
    N/A.
    **Range:**
    N/A.
    **Default Value:**
    N/A.
  --ids.[N]
    required    array<string>    body    ID of the shard group to be deleted. At least two shards must be retained.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS BatchDeleteShards --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS BatchDeleteShards --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ids": [
      {}
    ]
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
hcloud DDS BatchDeleteShards --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition:**
    Task ID, which is returned only for pay-per-use instances.
    **Range:**
    N/A.
  order_id
    string    **Definition:**
    Order ID, which is returned only for yearly/monthly instances.
    **Range:**
    N/A.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "f6b99612-2e70-4a1d-82cc-285c06726155"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
