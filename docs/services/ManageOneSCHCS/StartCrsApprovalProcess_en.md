# StartCrsApprovalProcess

Start approval process in the CRS scenario.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/approval/v3.0/processes/start`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --callBackVerifyHostInfo
    required    string    query    Indicates the ip address and port.
  --object_id
    required    string    body    Indicates the ID of the object to be approved.
  --object_type
    required    string    body    Indicates the type of the object to be approved.
  --process_id
    required    string    body    Indicates the ID of the approval process.
  --approval_parameter_mode
    optional    string    body    approval parameter mode.
  --attachment_params
    optional    string    body    Additional parameters.
  --operate_type
    optional    string    body    Indicates the operate type of the approv object.
  --service_access_config_id
    optional    string    body    Indicates the ID of the service access config.
  --service_type
    optional    string    body    Indicates the type of the approv object.
  --user_id
    optional    string    body    Indicates the ID of the applicant.
  --user_name
    optional    string    body    Indicates the name of the applicant.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS StartCrsApprovalProcess --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS StartCrsApprovalProcess --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "approval_parameter_mode": "value",
    "attachment_params": "value",
    "object_id": "value",
    "object_type": "value",
    "operate_type": "value",
    "process_id": "value",
    "service_access_config_id": "value",
    "service_type": "value",
    "user_id": "value",
    "user_name": "value"
  },
  "query": {
    "callBackVerifyHostInfo": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS StartCrsApprovalProcess --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

No built-in error code data for this service.
