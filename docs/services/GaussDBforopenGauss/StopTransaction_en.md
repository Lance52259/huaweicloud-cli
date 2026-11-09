# StopTransaction

This API is used to manually terminate transactions.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/transactions/kill`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn 
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --component_id
    required    string    body    **Definition**:
    Component ID. Only CNs or DNs of the non-log type are supported.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --node_id
    required    string    body    **Definition**:
    Node ID. Only CNs or DNs of the non-log type are supported.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --session_ids.[N]
    required    array<integer>    body    IDs of transactions terminated.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss StopTransaction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss StopTransaction --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "component_id": "dn_6001",
    "node_id": "42cbf784585e419d9eb33c005f4ced94no14",
    "session_ids": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss StopTransaction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  session_ids.[N]
    array<string>    **Definition**:
    IDs of transactions terminated.
  success
    boolean    **Definition**:
    Whether the transaction termination operation is successful.
    **Range**:
    -true：successful
    -false：failed
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sessionIds": [
    "25347"
  ],
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
