# CreateBack

Create a manual backup.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/backups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL CreateBack --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL CreateBack --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "database_tables": [
      {
        "database_name": "string",
        "table_names": [
          {}
        ]
      }
    ],
    "description": "string",
    "name": "string"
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
hcloud GaussDBforNoSQL CreateBack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  backup_id
    string    Backup ID.
  job_id
    string    Job ID.
```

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
