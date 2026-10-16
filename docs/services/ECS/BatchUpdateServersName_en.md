# BatchUpdateServersName

This API is used to modify ECSs in a batch.

Only ECS names can be changed in a batch, and the maximum number is 1000 at a time.

- Service: ECS (ECS)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/cloudservers/server-name`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    Specifies the changed name of the ECSs.
    
    The rules are as follows:
    
    Consists of a maximum of 64 characters, including uppercase letters, lowercase letters, digits, hyphens (-), underscores (_), and periods (.).
    
    After you change ECS names in a batch, the system does not automatically add a digital suffix to the changed names. For example, there are three ECSs, test_0001, test_0002, and test_0003. After their names are changed to develop in a batch, their changed names are all develop.
  --servers.[N].id
    required    string    body    ECS Instance ID
  --dry_run
    optional    boolean    body    Specifies whether to check the request and change ECS names.
    
    - true: indicates that only the name change request is sent and the names of the ECSs will not be changed. Check items include mandatory parameters, request format, and service restrictions. If the check fails, the system returns an error. If the check result is as expected, the system properly responds.
    - false: indicates that the name change request is sent and the ECS names will be changed if the check result is as expected.
    
    The default value is false.
```

## Examples

```bash
hcloud ECS BatchUpdateServersName --cli-profile=profileName --project_id=value --name=value --servers.[N].id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  response.[N].id
    string    ECS Instance ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "response": [
    {
      "id": "616fb98f-46ca-475e-917e-2563e5a8cd19"
    },
    {
      "id": "516fb98f-46ca-475e-917e-2563e5a8cd12"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
