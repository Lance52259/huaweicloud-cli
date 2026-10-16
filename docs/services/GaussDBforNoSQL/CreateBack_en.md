# CreateBack

Create a manual backup.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/backups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --description
    required    string    body    Manual backup description.
    Value: A string of up to 256 characters and cannot contain >! <"&'= Special characters.
  --name
    required    string    body    Manual backup name. Value: A string of 4 to 64 characters, it must start with a letter (A to Z or a to z), and is case sensitive. It can contain letters, digits (0 to 9), hyphens (-), or underscores (_).
  --database_tables.[N].database_name
    optional    string    body    **Definition**
    Database name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --database_tables.[N].table_names.[N]
    optional    array<string>    body    **Definition**
    Table names.
    **Constraints**
    N/A
    **Range**
    - If this parameter is empty, backups are created for databases.
    - If this parameter is not empty, backups are created for tables.
    
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud GaussDBforNoSQL CreateBack --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL CreateBack --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "database_tables": [
      {
        "database_name": "value",
        "table_names": [
          {}
        ]
      }
    ],
    "description": "value",
    "name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL CreateBack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backup_id": "646d88d0b03f4fd2ae944ae2a33bcb6ain06",
  "job_id": "8061ceaf-b319-4315-9338-7f3de8e26f05"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
