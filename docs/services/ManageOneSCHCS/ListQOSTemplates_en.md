# ListQOSTemplates

Querying QoS Specification List.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/qostemplates`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --limit
    optional    string    query    Indicates the number of data records displayed on each page. The value must be a positive integer.
  --name
    optional    string    query    Indicates the QoS specification name.
  --priority
    optional    string    query    Indicates the priority.
  --start
    optional    string    query    Indicates the start position of the query. The value must be a non-negative integer.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListQOSTemplates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListQOSTemplates --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": "value",
    "name": "value",
    "priority": "value",
    "start": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListQOSTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "qos_templates": [
    {
      "accept_average_bandwidth": 4000,
      "accept_burst_size": 4000,
      "accept_max_bandwidth": 4000,
      "id": "0",
      "name": "qos-default",
      "priority": 2,
      "send_average_bandwidth": 4000,
      "send_burst_size": 4000,
      "send_max_bandwidth": 4000
    }
  ],
  "total": 0
}
```

## Common Error Codes

No built-in error code data for this service.
