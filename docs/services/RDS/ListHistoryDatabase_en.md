# ListHistoryDatabase

Query the recoverable libraries at a specified point in time

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/{{engine}}/instances/history/databases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --engine
    required    string    path    Database engine. The supported engines are as follows, not case sensitive：postgresql,mysql
  --instance_ids.[N]
    required    array<string>    body    Instance ID
  --restore_time
    required    integer    body    Recovery point in time
  --database_name_like
    optional    string    body    Database name, fuzzy query
  --instance_name_like
    optional    string    body    Instance name, fuzzy query
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListHistoryDatabase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListHistoryDatabase --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "database_name_like": "value",
    "instance_ids": [
      {}
    ],
    "instance_name_like": "value",
    "restore_time": 1
  },
  "path": {
    "engine": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListHistoryDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "database_limit": 2000,
  "instances": [
    {
      "databases": [
        {
          "name": "db1",
          "total_tables": 2
        }
      ],
      "id": "5d742eda6e574ff3a003191638ef8c51in01",
      "name": "AUTO-GENERATED-INSTANCE-57-HA-LOCALSSD",
      "total_tables": 2
    }
  ],
  "table_limit": 20000
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
