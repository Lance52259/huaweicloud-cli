# ListCustomLlm

Query Custom LLM List

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/aiguard/custom-llms`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Parameter Description:**
    Page Size
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    10
  --model_name
    optional    string    query    **Parameter Description:**
    Model Name Filter
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --name
    optional    string    query    **Parameter Description:**
    Custom LLM Name Filter
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --offset
    optional    integer    query    **Parameter Description:**
    Offset
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListCustomLlm --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListCustomLlm --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "model_name": "value",
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListCustomLlm --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total count
  items.[N].id
    string    Custom LLM ID
  items.[N].name
    string    Custom LLM name
  items.[N].description
    string    Custom LLM description
  items.[N].model_name
    string    Model name
  items.[N].protocol
    string    Protocol type
  items.[N].url
    string    API address
  items.[N].referenced_policies.[N].policy_id
    string    Policy ID
  items.[N].referenced_policies.[N].policy_name
    string    Policy name
  items.[N].create_time
    integer    Creation time
  items.[N].update_time
    integer    Update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "create_time": 0,
      "description": "string",
      "id": "string",
      "model_name": "string",
      "name": "string",
      "protocol": "string",
      "referenced_policies": [
        {
          "policy_id": "string",
          "policy_name": "string"
        }
      ],
      "update_time": 0,
      "url": "string"
    }
  ],
  "total": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
