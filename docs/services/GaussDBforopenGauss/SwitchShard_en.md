# SwitchShard

You can perform a primary/standby switchover for one or more shards. In a group, only one new standby node can be promoted to primary.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/switch-shard`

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
  --shards.[N].component_id
    required    string    body    Component ID. It contains a maximum of 7 characters. It cannot be null or an empty string or contain spaces. Before verifying and using it, spaces are automatically filtered out. The value contains at least three types of the following: uppercase letters, lowercase letters, digits, and underscores (_). The component ID can be obtained by calling the ListComponentInfos API of the instance.
  --shards.[N].node_id
    required    string    body    Node ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss SwitchShard --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss SwitchShard --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "shards": [
      {
        "component_id": "dn_6001",
        "node_id": "a09c97a49b6a475c93ca314e58868beeno14"
      }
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
hcloud GaussDBforopenGauss SwitchShard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "e96bbb23-e053-4bd0-b0b7-16ad3f5d9b6d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
