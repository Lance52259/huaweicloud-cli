# ResumePluginExtensions

This API is used to enable or disable plug-in extensions for a specific database.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/config-plugin-extensions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --db_list.[N]
    required    array<string>    body    **Definition**:
    List of database names. For details about how to obtain the database names, see [Querying DB Instances](#EN-US_TOPIC_0000001977386834).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --extension_action
    required    string    body    **Definition**:
    Operation to be performed on the plug-in extension.
    **Constraints**:
    N/A
    **Range**:
    on: enabled.  off: disabled.
    **Default Value**:
    N/A
  --extension_name
    required    string    body    **Definition**:
    Plug-in extension name.
    **Constraints**:
    N/A
    **Range**:
    postgis: PostGIS vector module adapted for use with the database.  postgis_raster: PostGIS raster module adapted for use with the database.  postgis_sfcgal: PostGIS 3D algorithm module adapted for use with the database.  postgis_topology: PostGIS topology model adapted for use with the database.  yukon_geomodel: 3D model data module.  yukon_geogridcoder: spatial grid encoding module.
    **Default Value**:
    N/A
  --plugin_name
    required    string    body    **Definition**:
    Plug-in package name.
    **Constraints**:
    N/A
    **Range**:
    postgis: PostGIS is a geographic information system (GIS) add-on developed by SuperMap. It enhances geospatial data storage and management, supports 2D/3D integrated spatial data storage, and provides advanced GIS features to standard relational databases.
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ResumePluginExtensions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ResumePluginExtensions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "db_list": [
      {}
    ],
    "extension_action": true,
    "extension_name": "postgis-raster",
    "plugin_name": "postgis"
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
hcloud GaussDBforopenGauss ResumePluginExtensions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"success"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
