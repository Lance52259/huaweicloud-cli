# UpdateGaussMySqlDatabaseUserComment

This API is used to modify the description of a database user.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/db-users/comment`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --users.[N].comment
    required    string    body    Database user description. The value can contain a maximum of 512 characters. It cannot contain carriage returns or any of the following special characters: !<"='>&
    
    This parameter is only available for instances whose kernel version is 2.0.13.0 or later. To use this parameter, upgrade the kernel version.
  --users.[N].host
    required    string    body    Host address.
  --users.[N].name
    required    string    body    Database username.
```

## Examples

1. Run `hcloud GaussDB UpdateGaussMySqlDatabaseUserComment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateGaussMySqlDatabaseUserComment --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "users": [
      {
        "comment": "value",
        "host": "value",
        "name": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateGaussMySqlDatabaseUserComment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    ID of the task for modifying database user remarks.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
