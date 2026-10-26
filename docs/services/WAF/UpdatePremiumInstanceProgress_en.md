# UpdatePremiumInstanceProgress

This API is used to return dedicated mode access progress.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/premium-waf/host/{{host_id}}/access-progress`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    **Definition**
    ID of the domain name using dedicated access mode. To obtain the list of domain names using dedicated access mode, you can call the **ListPremiumHost** API.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
    **Default Value**
    0
  --status
    required    integer    body    **Definition**
    Completion information
    **Constraints**
    N/A
    **Range**
    - **0**: unfinished
    - **1**: finished
    - **2**: skipped
    **Default Value**
    N/A
  --step
    required    integer    body    **Definition**
    How to Develop
    **Constraints**
    N/A
    **Range**
    - **1**: Add the back-to-source IP addresses to the whitelist.
    - **2**: Test connectivity.
    - **3**: Modify DNS resolution.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF UpdatePremiumInstanceProgress --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdatePremiumInstanceProgress --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "status": 1,
    "step": 1
  },
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF UpdatePremiumInstanceProgress --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  step
    integer    **Definition**
    How to Develop
    **Constraints**
    N/A
    **Range**
    - **1**: Add the back-to-source IP addresses to the whitelist.
    - **2**: Test connectivity.
    - **3**: Modify DNS resolution.
    **Default Value**
    N/A
  status
    integer    **Definition**
    Completion information
    **Constraints**
    N/A
    **Range**
    - **0**: unfinished
    - **1**: finished
    - **2**: skipped
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": 0,
  "step": 1
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
