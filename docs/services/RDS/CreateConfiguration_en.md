# CreateConfiguration

This API is used to create a parameter template.

- Service: RDS (RDS)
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
    optional    string    header    Language
  --datastore.type
    required    string    body    DB engine. Its value can be any of the following and is case-insensitive:
     - **MySQL**
     - **PostgreSQL**
     - **SQLServer**
     - **MariaDB**
  --datastore.version
    required    string    body    DB engine version
     
     - MySQL: 5.6, 5.7, and 8.0 are supported. Example value: 5.7. MySQL 8.0 is available only for users with the required permission. You can contact customer service to apply for the permission.
     
     - PostgreSQL: 9.5, 9.6, 10, and 11 are supported. Example value: 9.6.
     
     - Microsoft SQL Server: 2017 Enterprise Edition, 2017 Standard Edition, 2017 Web Edition, 2014 Standard Edition, 2014 Enterprise Edition, 2016 Standard Edition, 2016 Enterprise Edition, 2012 Enterprise Edition, 2012 Standard Edition, 2012 Web Edition, 2008 R2 Enterprise Edition, 2008 R2 Web Edition, 2014 Web Edition, and 2016 Web Edition are supported. Example value: 2014_SE.
     For example, enter 2017_SE for 2017 Standard Edition, 2017_EE for 2017 Enterprise Edition, and 2017_WEB for 2017 Web Edition.
  --name
    required    string    body    Parameter template name. It contains a maximum of 64 characters and can contain only uppercase letters, lowercase letters, digits, hyphens (-), underscores (_), and periods (.).
  --description
    optional    string    body    Parameter template description. It contains a maximum of 256 characters except the following special characters: >!<"&'= Its value is left blank by default.
  --values.{*}
    optional    string    body    Parameter values defined by users based on the default parameter templates. If this parameter is not specified, no parameter value is to be changed.
     
     - **key**: parameter name. For example, in **"max_connections":"10"**, the key is **max_connections**. If **key** is left blank, the parameter value is not to be changed. If **key** is not empty, the parameter **value** cannot be empty, either.
     - **value**: parameter value. For example, in **"max_connections":"10"**, the value is **10**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS CreateConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS CreateConfiguration --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "datastore": {
      "type": "value",
      "version": "value"
    },
    "description": "value",
    "name": "value",
    "values": {
      "{*}": {
        "max_connections": "10"
      }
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
hcloud RDS CreateConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configuration": {
    "created": "2017-04-09T08:27:56+0800",
    "datastore_name": "mysql",
    "datastore_version_name": "5.6",
    "description": "configuration_test",
    "id": "463b4b58-d0e8-4e2b-9560-5dea4552fde9",
    "name": "configuration_test",
    "updated": "2017-04-09T08:27:56+0800"
  }
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
