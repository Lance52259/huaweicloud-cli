# StopSessionUseOpsTunnel

This API is used to query and kill specified sessions through the emergency channel.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/kill-session-use-ops-tunnel`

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
    Component ID.
    **Constraints**:
    Only the ID of a CN or DN (primary or standby) component deployed on the node specified by node_id is allowed.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --node_id
    required    string    body    **Definition**:
    Node ID.
    **Constraints**:
    This API is only available for nodes with CNs or DNs (primary or standby DNs) deployed.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --session_ids.[N]
    required    array<string>    body    **Definition**:
    IDs of sessions to be killed.
    **Constraints**:
    N/A
  --instance_id
    optional    string    body    **Definition**:
    Instance ID, which uniquely identifies an instance.
    **Constraints**:
    N/A
    **Range**:
    The value can contain 36 characters. Only letters and digits are allowed.
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss StopSessionUseOpsTunnel --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss StopSessionUseOpsTunnel --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "component_id": "dn_6001",
    "instance_id": "2f4d69e1170c4b129682773743c679e4in14",
    "node_id": "913966d38e554c8489e0a7cecab4099dno14",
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
hcloud GaussDBforopenGauss StopSessionUseOpsTunnel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  session_ids.[N]
    array<string>    **Definition**：
    IDs of sessions that were killed.
  success
    boolean    **Definition**：
    Check whether the operation is successful.
    **Range**:
    - true：successful.
    - false：failed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "session_ids": [
    "281440561845168"
  ],
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
