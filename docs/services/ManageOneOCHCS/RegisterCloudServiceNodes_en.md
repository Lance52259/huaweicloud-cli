# RegisterCloudServiceNodes

Register associations between cloud service nodes and monitoring templates,Only users under the op_service domain can use this interface.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /rest/mosmservice/v1/services/{{serviceId}}/node-monitors`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --serviceId
    required    string    path    Indicates the service ID, which can be obtained by calling the Querying Cloud Services API.
  --node-monitors.[N].hostIp
    required    string    body    Indicates the node IP address.
  --node-monitors.[N].monitorTemplateId
    required    string    body    Indicates the ID of the monitoring template.
  --node-monitors.[N].logConfig
    optional    string    body    Indicates the log template.
  --node-monitors.[N].macros.[N].macro
    optional    string    body    Indicates the variable name.
  --node-monitors.[N].macros.[N].value
    optional    string    body    Indicates the variable value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS RegisterCloudServiceNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS RegisterCloudServiceNodes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "node-monitors": [
      {
        "hostIp": "value",
        "logConfig": "value",
        "macros": [
          {
            "macro": "value",
            "value": "value"
          }
        ],
        "monitorTemplateId": "value"
      }
    ]
  },
  "path": {
    "serviceId": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS RegisterCloudServiceNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "hostIp": "127.0.0.1",
    "monitorTemplateId": "os_template",
    "result": true
  }
]
```

## Common Error Codes

No built-in error code data for this service.
