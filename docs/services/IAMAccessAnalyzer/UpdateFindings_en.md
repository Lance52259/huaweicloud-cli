# UpdateFindings

update the status of the specified findings.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `PUT /v5/analyzers/{{analyzer_id}}/findings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --analyzer_id
    required    string    path    Unique identifier of an analyzer
  --status
    required    string    body    Status of the findings to be updated.
    - **active**
    - **archived**
  --ids.[N]
    optional    array<string>    body    Unique identifier array of findings to be updated
  --resource_urn
    optional    string    body    Unique identifier of a resource
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAMAccessAnalyzer UpdateFindings --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAMAccessAnalyzer UpdateFindings --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ids": [
      {}
    ],
    "resource_urn": "value",
    "status": "value"
  },
  "path": {
    "analyzer_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAMAccessAnalyzer UpdateFindings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
