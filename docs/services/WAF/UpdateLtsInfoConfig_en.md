# UpdateLtsInfoConfig

This API is used to enable or disable Log Tank Service (LTS) for WAF logging and to configure log groups and streams. You can obtain the log group ID and log stream ID from LTS. The log stream ID must belong to the log group you configure.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/waf/config/lts/{{ltsconfig_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ltsconfig_id
    required    string    path    LTS configuration ID, which can be obtained by calling the **ShowLtsInfoConfig** API.
  --enterprise_project_id
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - **A specific enterprise project ID**: Enter a maximum of 36 characters.
    
    **Default Value**
    0
  --enabled
    optional    boolean    body    Whether to enable LTS for logging.
    - **false**: disabled
    - **true**: enabled.
  --ltsIdInfo.ltsAccessStreamID
    optional    string    body    Access log stream ID.
  --ltsIdInfo.ltsAttackStreamID
    optional    string    body    Attack log stream ID.
  --ltsIdInfo.ltsGroupId
    optional    string    body    Log group ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF UpdateLtsInfoConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdateLtsInfoConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enabled": true,
    "ltsIdInfo": {
      "ltsAccessStreamID": "string",
      "ltsAttackStreamID": "string",
      "ltsGroupId": "string"
    }
  },
  "path": {
    "ltsconfig_id": "value",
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
hcloud WAF UpdateLtsInfoConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    LTS configuration ID.
  enabled
    boolean    Whether to enable LTS for logging.
    - **false**: disabled
    - **true**: enabled.
  ltsIdInfo.ltsGroupId
    string    Log group ID.
  ltsIdInfo.ltsAccessStreamID
    string    Access log stream ID.
  ltsIdInfo.ltsAttackStreamID
    string    Attack log stream ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enabled": true,
  "id": "c89a667487734f6a95e9967d1f373c77",
  "ltsIdInfo": {
    "ltsAccessStreamID": "4bcff74d-f649-41c8-8325-1b0a264ff683",
    "ltsAttackStreamID": "0a7ef713-cc3e-418d-abda-85df04db1a3c",
    "ltsGroupId": "f4fa07f6-277b-4e4a-a257-26508ece81e6"
  }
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
