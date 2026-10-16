# CopyInstanceConfigurations

This API is used to replicate the parameter template of an instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/configurations/{{configuration_id}}/copy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
  --configuration_id
    required    string    path    Parameter template ID.
    
    To obtain the value, see [Querying Details of a DB Instance] (https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlInstanceInfo.html).
    
    After the request is processed, this parameter value is the value of **configuration_id** in the response body.
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --name
    required    string    body    Name of a parameter template generated after replication.
    
    The template name can contain 1 to 64 characters. Only letters (case-sensitive), digits, hyphens (-), underscores (_), and periods (.) are allowed.
  --description
    optional    string    body    Description of a parameter template generated after replication. This parameter is left blank by default.
    
    The description can contain a maximum of 256 characters. It cannot contain carriage returns or any of the following special characters: !<"='>&
```

## Examples

1. Run `hcloud GaussDB CopyInstanceConfigurations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CopyInstanceConfigurations --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "name": "value"
  },
  "path": {
    "configuration_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB CopyInstanceConfigurations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  configuration_id
    string    Parameter template ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configuration_id": "c82d8c54c4c7416a946f58d9ee89ed8epr07"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
