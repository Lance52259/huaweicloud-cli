# CreateSearchCriterias

Add Quick Query

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/groups/{{group_id}}/topics/{{topic_id}}/search-criterias`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    Specifies the group ID of the log group to which the log stream to be queried belongs. Generally, the value is a string of 36 characters.
    
    Default value: None
    
    Minimum length: 36
    
    Maximum length: 36
  --topic_id
    required    string    path    Log stream ID.
  --criteria
    required    string    body    Quick query field
  --name
    required    string    body    Creating a Quick Query Name
  --search_type
    required    string    body    Original log of the query type: ORIGINALLOG
    Visualization log: Visualization
  --eps_id
    optional    string    body    Enterprise project ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS CreateSearchCriterias --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS CreateSearchCriterias --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "criteria": "value",
    "eps_id": "value",
    "name": "value",
    "search_type": "value"
  },
  "path": {
    "group_id": "value",
    "project_id": "value",
    "topic_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS CreateSearchCriterias --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "0eb379f5-f847-4d25-ba89-05967bf1bae3"
}
```
### Error response example (HTTP 400)

```json
{
  "message": {
    "code": "LTS.0208",
    "details": "The log stream does not existed"
  }
}
```
### Error response example (HTTP 500)

```json
{
  "message": {
    "code": "LTS.0203",
    "details": "Internal Server Error"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
