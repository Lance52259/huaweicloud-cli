# CreateGaussMySqlConfiguration

This API is used to create a parameter template. The following information needs to be configured: template name, description, DB engine version, and parameter values.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/configurations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --name
    required    string    body    Parameter template name.
    
    The template name can contain 1 to 64 characters. Only letters (case-sensitive), digits, hyphens (-), underscores (_), and periods (.) are allowed.
  --datastore.type
    optional    string    body    DB engine. Currently, only **gaussdb-mysql** is supported.
  --datastore.version
    optional    string    body    DB engine version. To obtain the details about supported DB engine versions, call the API for querying the DB engine versions.
  --description
    optional    string    body    Parameter template description. This parameter is left blank by default.
    
    The description can contain a maximum of 256 characters. It cannot contain carriage returns or any of the following special characters: !<"='>&
  --parameter_values.{*}
    optional    string    body    Mapping between parameter names and parameter values. You can specify parameter values based on the parameters in the default parameter template.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CreateGaussMySqlConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CreateGaussMySqlConfiguration --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "datastore": {
      "type": "string",
      "version": "string"
    },
    "description": "string",
    "name": "string",
    "parameter_values": {
      "{*}": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB CreateGaussMySqlConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  configurations.id
    string    Parameter template ID.
  configurations.name
    string    Parameter template name.
  configurations.description
    string    Parameter template description.
  configurations.datastore.type
    string    DB engine. Currently, only **gaussdb-mysql** is supported.
  configurations.datastore.version
    string    DB engine version. To obtain the details about supported DB engine versions, call the API for querying the DB engine versions.
  configurations.created
    string    Creation time in the "yyyy-MM-ddTHH:mm:ssZ" format.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset.
  configurations.updated
    string    Update time in the "yyyy-MM-ddTHH:mm:ssZ" format.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configurations": {
    "created": "2022-05-15T11:53:34+0000",
    "datastore": {
      "type": "gaussdb-mysql",
      "version": "8.0"
    },
    "description": "parameter1",
    "id": "887ea0d1bb0843c49e8d8e5a09a95652pr07",
    "name": "myparameter",
    "updated": "2022-05-15T11:53:34+0000"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
