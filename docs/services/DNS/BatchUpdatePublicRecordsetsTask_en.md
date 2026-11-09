# BatchUpdatePublicRecordsetsTask

This API is used to submit the task for modifying record sets of public zones in batches and return the task ID.

**[Public zones are global resources. Select the CN North-Beijing4 (cn-north-4) region.](tag:hws)**
**[Public zones are global resources. Select the AP-Singapore (ap-southeast-3) region.](tag:hws_hk)**

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2.1/operation-task/batch-update-recordset`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --filter.conditions.[N].condition
    required    string    body    **Definition**
    The key of the filter condition.
    **Constraints**
    N/A
    **Range**
    - **host_name**: the name of the record set.
    
    **Default Value**
    N/A
  --filter.relation
    required    string    body    **Definition**
    Logical relationship between filter conditions.
    **Constraints**
    N/A
    **Range**
    - OR
    - AND
    
    **Default Value**
    N/A
  --update_info.key
    required    string    body    **Definition**
    Key of the information to be modified.
    **Constraints**
    N/A
    **Range**
    - **host_name**: the name of the record set.
    - **rr_value**: the value of the record set.
    
    **Default Value**
    N/A
  --update_info.values.[N]
    required    array<string>    body    **Definition**
    Key of the information to be modified.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --zone_names.[N]
    required    array<string>    body    **Definition**
    The zone that hosts the record set.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --filter.conditions.[N].value
    optional    string    body    **Definition**
    The value of the filter condition.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS BatchUpdatePublicRecordsetsTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS BatchUpdatePublicRecordsetsTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "filter": {
      "conditions": [
        {
          "condition": "string",
          "value": "string"
        }
      ],
      "relation": "string"
    },
    "update_info": {
      "key": "string",
      "values": [
        {}
      ]
    },
    "zone_names": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS BatchUpdatePublicRecordsetsTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  task_id
    string    **Definition**
    ID of the batch operation task.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "task_id": "97a820bba45f04abba75f9f82525fb11"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
