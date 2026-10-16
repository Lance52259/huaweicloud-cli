# ListPolicies

This API is used to query permission policies of a specified stream.

- Service: DIS (DIS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/streams/{{stream_name}}/policies`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --stream_name
    required    string    path    Stream name
```

## Examples

```bash
hcloud DIS ListPolicies --cli-profile=profileName --project_id=value --stream_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  stream_id
    string    Unique ID of the stream
  rules.[N].principal
    string    ID of the authorized user
  rules.[N].principal_name
    string    Name of the authorized user.If the permission is granted to all sub-users of a tenant, the format is **domainName.***. If the permission is granted to a specified sub-user of a tenant, the format is **domainName.userName**.
  rules.[N].action_type
    string    Authorization operation type.
    
    - **putRecords**: uploading data
    - **getRecords**: downloading data
  rules.[N].effect
    string    Authorization impact type.
    
    - **accept**: The authorization operation is allowed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rules": [
    {
      "action_type": "putRecords",
      "effect": "accept",
      "principal": "3b3f237122574xxxxb74482ae11005ba.*",
      "principal_name": "anotherusername"
    }
  ],
  "streamId": "CiFdELMr0401K9GGZlp"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
