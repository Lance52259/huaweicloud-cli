# GetScriptJobStatistics

Query: instance status statistics.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/job/script/orders/{{execute_uuid}}/statistics`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Internationalization flag. zh-cn indicates Chinese, and en-us indicates English.
  --x-project-id
    optional    string    header    Project ID. One project corresponds to one region.
  --x-user-profile
    optional    string    header    IAM5.0 user information
  --execute_uuid
    required    string    path    Execution ID of a script service ticket, which is obtained from the response bodies of executeJobScript and ListJobScriptOrders.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC GetScriptJobStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC GetScriptJobStatistics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "execute_uuid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC GetScriptJobStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.total_instance
    integer    Total instances.
  data.execute_statistics.[N].instance_status
    string    Execution instance status
  data.execute_statistics.[N].instance_count
    integer    Number of instances executed in this state
  data.execute_statistics.[N].batch_indexes.[N]
    array<integer>    Batch index list in this state
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "execute_statistics": [
      {
        "batch_indexes": [],
        "instance_count": 0,
        "instance_status": "READY"
      },
      {
        "batch_indexes": [],
        "instance_count": 0,
        "instance_status": "PROCESSING"
      },
      {
        "batch_indexes": [],
        "instance_count": 0,
        "instance_status": "ABNORMAL"
      },
      {
        "batch_indexes": [
          1
        ],
        "instance_count": 1,
        "instance_status": "CANCELED"
      },
      {
        "batch_indexes": [],
        "instance_count": 0,
        "instance_status": "FINISHED"
      }
    ],
    "total_instance": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
