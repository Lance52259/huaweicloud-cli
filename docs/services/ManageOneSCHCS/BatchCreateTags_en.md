# BatchCreateTags

This API is used to create or delete tags. Tags can be created or deleted in batches.
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/tag/v3.0/tags`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --action
    required    string    body    Indicates the operation performed on the tag. The tag can be created or deleted.
  --tags.[N].key
    required    string    body    Indicates the tag key, which can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed. The value cannot start with two consecutive underscores (_).
  --tags.[N].id
    optional    string    body    Indicates the tag ID. This parameter is reserved and not used at present.
  --tags.[N].value
    optional    string    body    Indicates the tag value, which can contain a maximum of 43 characters. Only letters, digits, underscores (_), periods (.), and hyphens (-) are allowed. This parameter is mandatory during creation.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS BatchCreateTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS BatchCreateTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "id": "value",
        "key": "value",
        "value": "value"
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS BatchCreateTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
