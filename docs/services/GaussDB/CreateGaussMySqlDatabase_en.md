# CreateGaussMySqlDatabase

This API is used to create a database for a TaurusDB instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/databases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --databases.[N].character_set
    required    string    body    Database character set, for example, **utf8mb4** or **gbk**.
  --databases.[N].name
    required    string    body    Specifies the database name. The database name contains 1 to 64 characters, including letters, digits, underscores (_), and hyphens (-). The total length of hyphens (-) cannot exceed 10 characters and cannot contain other special characters.
  --databases.[N].comment
    optional    string    body    Database remarks. The value contains a maximum of 512 characters and cannot contain carriage return characters or special characters. <"='>&.
  --databases.[N].users.[N].host
    optional    string    body    Host IP address.
  --databases.[N].users.[N].name
    optional    string    body    Database username.
  --databases.[N].users.[N].readonly
    optional    boolean    body    Whether the permission is read-only.
    - **true**: read-only
    - **false**: read/write
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CreateGaussMySqlDatabase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CreateGaussMySqlDatabase --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "databases": [
      {
        "character_set": "string",
        "comment": "string",
        "name": "string",
        "users": [
          {
            "host": "string",
            "name": "string",
            "readonly": true
          }
        ]
      }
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
hcloud GaussDB CreateGaussMySqlDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  job_id
    string    ID of the task for creating a database.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
