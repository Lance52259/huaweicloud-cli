# CreatePolicies

This API is used to add permission policies to a specified stream.

- Service: DIS (DIS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/streams/{{stream_name}}/policies`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --stream_name
    required    string    path    Name of the stream for which you want to add an authorization policy
  --action_type
    required    string    body    Authorization operation type.
    
    - **putRecords**: uploading data
    - **getRecords**: downloading data
  --effect
    required    string    body    Authorization impact type.
    
    - **accept**: The authorization operation is allowed.
  --principal_name
    required    string    body    Authorized user.
    
    If the permission is granted to a specified tenant, the format is **domainName.***. If the permission is granted to a specified sub-user of a tenant, the format is **domainName.userName**.
    
    You can add multiple accounts and separate them by commas (,), for example, **domainName1.userName1,domainName2.userName2**.
  --stream_id
    required    string    body    Unique ID of the stream
```

## Examples

1. Run `hcloud DIS CreatePolicies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DIS CreatePolicies --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action_type": "value",
    "effect": "value",
    "principal_name": "value",
    "stream_id": "value"
  },
  "path": {
    "project_id": "value",
    "stream_name": "value"
  }
}
```

```bash
hcloud DIS CreatePolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
