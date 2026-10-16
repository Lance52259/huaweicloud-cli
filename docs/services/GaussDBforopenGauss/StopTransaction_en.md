# StopTransaction

This API is used to manually terminate transactions.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/transactions/kill`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud GaussDBforopenGauss StopTransaction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss StopTransaction --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "component_id": "value",
    "node_id": "value",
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

```bash
hcloud GaussDBforopenGauss StopTransaction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
